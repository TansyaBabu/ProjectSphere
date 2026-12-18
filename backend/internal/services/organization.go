package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

// OrganizationService covers the company profile, role permissions and support access.
type OrganizationService struct{ base }

// Get returns the caller's organization.
func (s *OrganizationService) Get(ctx context.Context, p auth.Principal) (dto.Tenant, error) {
	t, err := s.store.Tenants.Get(ctx, p.TenantID)
	if err != nil {
		return dto.Tenant{}, found(err, "Organization")
	}
	return dto.NewTenant(t), nil
}

// Update edits the caller's organization.
func (s *OrganizationService) Update(ctx context.Context, p auth.Principal, in dto.TenantRequest) (dto.Tenant, error) {
	var t *ent.Tenant
	err := s.store.Tx(ctx, func(tx *repository.Store) (err error) {
		if t, err = tx.Tenants.Update(ctx, p.TenantID, tenantInput(in)); err != nil {
			return found(err, "Organization")
		}
		return record(ctx, tx, p, event{"organization.updated", "organization", &p.TenantID, nil, "Updated the organization profile"})
	})
	if err != nil {
		return dto.Tenant{}, err
	}
	return dto.NewTenant(t), nil
}

var configurableRoles = []string{auth.RoleProjectManager, auth.RoleTeamMember}

// Permissions returns the role matrix: defaults with this tenant's changes applied.
func (s *OrganizationService) Permissions(ctx context.Context) (dto.Permissions, error) {
	out := dto.Permissions{Catalogue: auth.Catalogue, Roles: map[string]map[auth.Permission]bool{}}
	for _, role := range configurableRoles {
		out.Roles[role] = auth.DefaultPermissions(role)
	}
	overrides, err := s.store.Permissions.Overrides(ctx, "")
	for _, o := range overrides {
		out.Roles[string(o.Role)][auth.Permission(o.Permission)] = o.Allowed
	}
	return out, err
}

// UpdatePermissions stores the matrix. Only differences from the defaults are kept.
func (s *OrganizationService) UpdatePermissions(ctx context.Context, p auth.Principal, in dto.PermissionsRequest) (dto.Permissions, error) {
	changes := map[string]map[string]bool{}
	for role, perms := range in.Roles {
		if role != auth.RoleProjectManager && role != auth.RoleTeamMember {
			return dto.Permissions{}, apperr.Field("roles", "Only project managers and team members can be configured")
		}
		changes[role] = map[string]bool{}
		defaults := auth.DefaultPermissions(role)
		for perm, allowed := range perms {
			if !auth.KnownPermission(auth.Permission(perm)) {
				return dto.Permissions{}, apperr.Field("roles", "Unknown permission: "+perm)
			}
			if defaults[auth.Permission(perm)] != allowed {
				changes[role][perm] = allowed
			}
		}
	}
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if err := tx.Permissions.Replace(ctx, changes); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"permissions.updated", "organization", &p.TenantID, nil, "Changed role permissions"})
	})
	if err != nil {
		return dto.Permissions{}, err
	}
	return s.Permissions(ctx)
}

func newSupportAccess(g *ent.SupportGrant) dto.SupportAccess {
	out := dto.SupportAccess{Active: true, Reason: g.Reason, ExpiresAt: &g.ExpiresAt}
	if g.Edges.Granter != nil {
		out.GrantedBy = g.Edges.Granter.Name
	}
	return out
}

// SupportAccess returns the current grant.
func (s *OrganizationService) SupportAccess(ctx context.Context) (dto.SupportAccess, error) {
	g, err := s.store.Support.Active(ctx)
	if ent.IsNotFound(err) {
		return dto.SupportAccess{}, nil
	}
	if err != nil {
		return dto.SupportAccess{}, err
	}
	return newSupportAccess(g), nil
}

// GrantSupport authorizes platform support for a number of hours, replacing any current grant.
func (s *OrganizationService) GrantSupport(ctx context.Context, p auth.Principal, in dto.SupportAccessRequest) (dto.SupportAccess, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if _, err := tx.Support.RevokeAll(ctx); err != nil {
			return err
		}
		if _, err := tx.Support.Create(ctx, p.UserID, in.Reason, time.Now().Add(time.Duration(in.Hours)*time.Hour)); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"support.granted", "organization", &p.TenantID, nil,
			fmt.Sprintf("Authorized platform support for %d h: %s", in.Hours, in.Reason)})
	})
	if err != nil {
		return dto.SupportAccess{}, err
	}
	return s.SupportAccess(ctx)
}

// RevokeSupport ends support access at once.
func (s *OrganizationService) RevokeSupport(ctx context.Context, p auth.Principal) error {
	return s.store.Tx(ctx, func(tx *repository.Store) error {
		n, err := tx.Support.RevokeAll(ctx)
		if err != nil || n == 0 {
			return err
		}
		return record(ctx, tx, p, event{"support.revoked", "organization", &p.TenantID, nil, "Ended platform support access"})
	})
}

// UserService manages the people of an organization.
type UserService struct{ base }

// List returns the organization's users.
func (s *UserService) List(ctx context.Context, f repository.UserFilter) (dto.List[dto.User], error) {
	rows, total, err := s.store.Users.List(ctx, f)
	return dto.List[dto.User]{Items: dto.Map(rows, dto.NewUser), Total: total, Page: f.Number, PageSize: f.Size}, err
}

// Get returns one user of the organization.
func (s *UserService) Get(ctx context.Context, id uuid.UUID) (dto.User, error) {
	u, err := s.store.Users.Get(ctx, id)
	if err != nil {
		return dto.User{}, found(err, "User")
	}
	return dto.NewUser(u), nil
}

func userInput(in dto.UserRequest) repository.UserInput {
	return repository.UserInput{Name: in.Name, Email: normalizeEmail(in.Email), Role: in.Role, JobTitle: in.JobTitle, Phone: in.Phone}
}

func emailFree(ctx context.Context, tx *repository.Store, email string, except uuid.UUID) error {
	taken, err := tx.Users.EmailTaken(tenancy.WithSystem(ctx), email, except)
	if err == nil && taken {
		return apperr.Field("email", "This email already has an account")
	}
	return err
}

// Create adds a user.
func (s *UserService) Create(ctx context.Context, p auth.Principal, in dto.CreateUserRequest) (dto.User, error) {
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return dto.User{}, err
	}
	var u *ent.User
	err = s.store.Tx(ctx, func(tx *repository.Store) (err error) {
		ui := userInput(in.UserRequest)
		if err = emailFree(ctx, tx, ui.Email, uuid.Nil); err != nil {
			return err
		}
		if u, err = tx.Users.Create(ctx, ui, hash); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"user.created", "user", &u.ID, nil, "Added " + u.Name + " as " + roleLabel(in.Role)})
	})
	if err != nil {
		return dto.User{}, err
	}
	return dto.NewUser(u), nil
}

func roleLabel(role string) string {
	return map[string]string{auth.RoleOrgAdmin: "organization admin", auth.RoleProjectManager: "project manager",
		auth.RoleTeamMember: "team member"}[role]
}

// Update edits a user. Role changes that would leave the organization without an
// admin, or a project without a valid manager, are refused.
func (s *UserService) Update(ctx context.Context, p auth.Principal, id uuid.UUID, in dto.UserRequest) (dto.User, error) {
	var u *ent.User
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		current, err := tx.Users.Get(ctx, id)
		if err != nil {
			return found(err, "User")
		}
		ui := userInput(in)
		if err := emailFree(ctx, tx, ui.Email, id); err != nil {
			return err
		}
		if string(current.Role) != in.Role {
			if id == p.UserID {
				return apperr.Conflict("You cannot change your own role")
			}
			if err := s.keepAdmin(ctx, tx, id); err != nil {
				return err
			}
			if in.Role == auth.RoleTeamMember {
				if err := managesNothing(ctx, tx, id); err != nil {
					return err
				}
			}
		}
		if u, err = tx.Users.Update(ctx, id, ui); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"user.updated", "user", &id, nil, "Updated " + u.Name})
	})
	if err != nil {
		return dto.User{}, err
	}
	return dto.NewUser(u), nil
}

func (s *UserService) keepAdmin(ctx context.Context, tx *repository.Store, leaving uuid.UUID) error {
	admins, err := tx.Users.LockAdmins(ctx)
	if err == nil && len(admins) == 1 && admins[0] == leaving {
		return apperr.Conflict("The organization needs at least one active admin")
	}
	return err
}

func managesNothing(ctx context.Context, tx *repository.Store, id uuid.UUID) error {
	n, err := tx.Projects.ManagedOpen(ctx, id)
	if err == nil && n > 0 {
		return apperr.Conflict(fmt.Sprintf("This person manages %d open project(s). Choose another manager first", n))
	}
	return err
}

// SetActive activates or deactivates a user. Deactivation ends their sessions.
func (s *UserService) SetActive(ctx context.Context, p auth.Principal, id uuid.UUID, active bool) (dto.User, error) {
	if id == p.UserID {
		return dto.User{}, apperr.Conflict("You cannot change the status of your own account")
	}
	var u *ent.User
	err := s.store.Tx(ctx, func(tx *repository.Store) (err error) {
		if u, err = tx.Users.Get(ctx, id); err != nil {
			return found(err, "User")
		}
		e := event{"user.activated", "user", &id, nil, "Activated " + u.Name}
		if !active {
			e.action, e.summary = "user.deactivated", "Deactivated "+u.Name
			if err := s.keepAdmin(ctx, tx, id); err != nil {
				return err
			}
			if err := managesNothing(ctx, tx, id); err != nil {
				return err
			}
			if err := tx.Sessions.RevokeUser(ctx, id, uuid.Nil); err != nil {
				return err
			}
		}
		if u, err = tx.Users.SetActive(ctx, id, active); err != nil {
			return err
		}
		return record(ctx, tx, p, e)
	})
	if err != nil {
		return dto.User{}, err
	}
	return dto.NewUser(u), nil
}

// ResetPassword sets a new password for a user and signs them out everywhere.
func (s *UserService) ResetPassword(ctx context.Context, p auth.Principal, id uuid.UUID, password string) error {
	if id == p.UserID {
		return apperr.Conflict("Change your own password on the profile page")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repository.Store) error {
		u, err := tx.Users.Get(ctx, id)
		if err != nil {
			return found(err, "User")
		}
		if err := tx.Users.SetPassword(ctx, id, hash); err != nil {
			return err
		}
		if err := tx.Sessions.RevokeUser(ctx, id, uuid.Nil); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"user.password_reset", "user", &id, nil, "Reset the password of " + u.Name})
	})
}
