package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/tenant"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

// AuthService handles sign-in, sessions and the caller's own account.
type AuthService struct {
	base
	tokens   *auth.Tokens
	platform *PlatformService
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Login checks credentials and opens a session. The tenant comes from the user's row.
func (s *AuthService) Login(ctx context.Context, in dto.LoginRequest, ip, agent string) (dto.LoginResponse, error) {
	var out dto.LoginResponse
	sys := tenancy.WithSystem(ctx)
	u, err := s.store.Users.ByEmail(sys, normalizeEmail(in.Email))
	if err != nil && !ent.IsNotFound(err) {
		return out, err
	}
	if err != nil {
		auth.FakeCheck(in.Password)
		return out, apperr.Unauthorized("Email or password is incorrect")
	}
	if !auth.CheckPassword(u.PasswordHash, in.Password) {
		return out, apperr.Unauthorized("Email or password is incorrect")
	}
	if err := usable(u); err != nil {
		return out, err
	}
	settings, err := s.platform.Settings(ctx)
	if err != nil {
		return out, err
	}
	expires := time.Now().Add(time.Duration(settings.SessionHours) * time.Hour)
	sess, err := s.store.Sessions.Create(sys, u.ID, expires, ip, agent)
	if err != nil {
		return out, err
	}
	p, scoped, err := s.principal(ctx, u, sess.ID, ip)
	if err != nil {
		return out, err
	}
	if err := s.store.Users.TouchLogin(sys, u.ID); err != nil {
		return out, err
	}
	if err := record(scoped, s.store, p, event{"user.login", "user", &u.ID, nil, u.Name + " signed in"}); err != nil {
		return out, err
	}
	token, err := s.tokens.Issue(u.ID, sess.ID, p.TenantID, p.Role, expires)
	if err != nil {
		return out, err
	}
	out = dto.LoginResponse{Token: token, ExpiresAt: expires, Redirect: "/app/dashboard", User: me(u, p)}
	if p.IsPlatform() {
		out.Redirect = "/admin/dashboard"
	}
	return out, nil
}

func usable(u *ent.User) error {
	if !u.Active {
		return apperr.Forbidden("This account is deactivated. Ask your organization admin to activate it")
	}
	if t := u.Edges.Tenant; t != nil && t.Status != tenant.StatusActive {
		return apperr.Forbidden("This organization is deactivated. Contact platform support")
	}
	return nil
}

// Authenticate turns a token into a principal and a scoped context. Everything
// that matters (active flags, role, tenant, permissions) is read from the
// database, so a change takes effect on the next request.
func (s *AuthService) Authenticate(ctx context.Context, token, ip string) (auth.Principal, context.Context, error) {
	expired := apperr.Unauthorized("Your session has ended. Sign in again")
	userID, sessionID, err := s.tokens.Verify(token)
	if err != nil {
		return auth.Principal{}, nil, expired
	}
	sess, err := s.store.Sessions.Active(tenancy.WithSystem(ctx), sessionID, userID)
	if ent.IsNotFound(err) {
		return auth.Principal{}, nil, expired
	}
	if err != nil {
		return auth.Principal{}, nil, err
	}
	if usable(sess.Edges.User) != nil {
		return auth.Principal{}, nil, expired
	}
	return s.principal(ctx, sess.Edges.User, sessionID, ip)
}

func (s *AuthService) principal(ctx context.Context, u *ent.User, session uuid.UUID, ip string) (auth.Principal, context.Context, error) {
	role := string(u.Role)
	p := auth.Principal{UserID: u.ID, SessionID: session, Role: role, Name: u.Name, Email: u.Email, IP: ip,
		Permissions: auth.DefaultPermissions(role)}
	if p.IsPlatform() {
		return p, tenancy.WithPlatform(ctx), nil
	}
	if u.TenantID == nil {
		return p, nil, errors.New("tenant user without a tenant")
	}
	p.TenantID = *u.TenantID
	scoped := tenancy.WithTenant(ctx, p.TenantID)
	if !p.IsOrgAdmin() {
		overrides, err := s.store.Permissions.Overrides(scoped, role)
		if err != nil {
			return p, nil, err
		}
		for _, o := range overrides {
			p.Permissions[auth.Permission(o.Permission)] = o.Allowed
		}
	}
	return p, scoped, nil
}

func me(u *ent.User, p auth.Principal) dto.Me {
	out := dto.Me{User: dto.NewUser(u), Permissions: []auth.Permission{}}
	for _, info := range auth.Catalogue {
		if p.Can(info.Key) {
			out.Permissions = append(out.Permissions, info.Key)
		}
	}
	if t := u.Edges.Tenant; t != nil {
		out.Organization = &dto.Organization{ID: t.ID, Name: t.Name, Slug: t.Slug}
	}
	return out
}

// Logout ends the current session.
func (s *AuthService) Logout(ctx context.Context, p auth.Principal) error {
	if err := s.store.Sessions.Revoke(ctx, p.SessionID); err != nil {
		return err
	}
	return record(ctx, s.store, p, event{"user.logout", "user", &p.UserID, nil, p.Name + " signed out"})
}

// Me returns the caller's profile.
func (s *AuthService) Me(ctx context.Context, p auth.Principal) (dto.Me, error) {
	u, err := s.store.Users.Get(ctx, p.UserID)
	if err != nil {
		return dto.Me{}, found(err, "User")
	}
	if p.TenantID != uuid.Nil {
		if u.Edges.Tenant, err = s.store.Tenants.Get(ctx, p.TenantID); err != nil {
			return dto.Me{}, err
		}
	}
	return me(u, p), nil
}

// UpdateProfile edits the caller's own details. Email and role are not included.
func (s *AuthService) UpdateProfile(ctx context.Context, p auth.Principal, in dto.ProfileRequest) (dto.Me, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if _, err := tx.Users.UpdateProfile(ctx, p.UserID, in.Name, in.JobTitle, in.Phone); err != nil {
			return found(err, "User")
		}
		return record(ctx, tx, p, event{"user.profile_updated", "user", &p.UserID, nil, p.Name + " updated their profile"})
	})
	if err != nil {
		return dto.Me{}, err
	}
	return s.Me(ctx, p)
}

// ChangePassword replaces the caller's password and ends their other sessions.
func (s *AuthService) ChangePassword(ctx context.Context, p auth.Principal, in dto.ChangePasswordRequest) error {
	u, err := s.store.Users.Get(ctx, p.UserID)
	if err != nil {
		return found(err, "User")
	}
	if !auth.CheckPassword(u.PasswordHash, in.CurrentPassword) {
		return apperr.Field("current_password", "This is not your current password")
	}
	hash, err := auth.HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.Users.SetPassword(ctx, p.UserID, hash); err != nil {
			return err
		}
		if err := tx.Sessions.RevokeUser(ctx, p.UserID, p.SessionID); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"user.password_changed", "user", &p.UserID, nil, p.Name + " changed their password"})
	})
}

// EnsureSuperAdmin creates the first super admin from configuration, once.
func (s *AuthService) EnsureSuperAdmin(ctx context.Context, name, email, password string) (bool, error) {
	if email == "" || password == "" {
		return false, nil
	}
	ctx = tenancy.WithSystem(ctx)
	n, err := s.store.Users.Count(ctx, auth.RoleSuperAdmin, false)
	if err != nil || n > 0 {
		return false, err
	}
	if msg := auth.PasswordProblem(password); msg != "" {
		return false, errors.New("SUPER_ADMIN_PASSWORD: " + msg)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return false, err
	}
	_, err = s.store.Users.Create(ctx, repository.UserInput{Name: name, Email: normalizeEmail(email), Role: auth.RoleSuperAdmin}, hash)
	return err == nil, err
}
