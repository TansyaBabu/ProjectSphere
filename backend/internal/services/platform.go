package services

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

// PlatformService is the super admin area.
type PlatformService struct{ base }

func tenantInput(in dto.TenantRequest) repository.TenantInput {
	return repository.TenantInput{Name: in.Name, ContactName: in.ContactName, ContactEmail: normalizeEmail(in.ContactEmail),
		ContactPhone: in.ContactPhone, Address: in.Address, Website: in.Website}
}

// Dashboard returns platform-wide totals.
func (s *PlatformService) Dashboard(ctx context.Context) (dto.PlatformDashboard, error) {
	var out dto.PlatformDashboard
	byStatus, err := s.store.Tenants.CountByStatus(ctx)
	if err != nil {
		return out, err
	}
	out.ActiveTenants, out.InactiveTenants = byStatus["active"], byStatus["inactive"]
	out.Tenants = out.ActiveTenants + out.InactiveTenants
	// Totals across tenants need the system scope. Only numbers leave this function.
	sys := tenancy.WithSystem(ctx)
	if out.Users, err = s.store.Users.CountInTenants(sys); err != nil {
		return out, err
	}
	if out.Projects, err = s.store.Projects.Count(sys); err != nil {
		return out, err
	}
	if out.Tasks, err = s.store.Tasks.Count(sys); err != nil {
		return out, err
	}
	logs, _, err := s.store.Audit.List(ctx, repository.AuditFilter{Page: repository.Page{Number: 1, Size: 8, Desc: true}})
	out.RecentActivity = dto.Map(logs, dto.NewAudit)
	return out, err
}

// Tenants lists organizations with their number of users.
func (s *PlatformService) Tenants(ctx context.Context, f repository.TenantFilter) (dto.List[dto.Tenant], error) {
	out := dto.List[dto.Tenant]{Page: f.Number, PageSize: f.Size}
	rows, total, err := s.store.Tenants.List(ctx, f)
	if err != nil {
		return out, err
	}
	out.Total = total
	out.Items, err = s.withCounts(ctx, rows)
	return out, err
}

func (s *PlatformService) withCounts(ctx context.Context, rows []*ent.Tenant) ([]dto.Tenant, error) {
	ids := dto.Map(rows, func(t *ent.Tenant) uuid.UUID { return t.ID })
	sys := tenancy.WithSystem(ctx)
	counts, err := s.store.Users.CountPerTenant(sys, ids)
	if err != nil {
		return nil, err
	}
	grants, err := s.store.Support.ActiveTenants(sys, ids)
	if err != nil {
		return nil, err
	}
	return dto.Map(rows, func(t *ent.Tenant) dto.Tenant {
		out, n, open := dto.NewTenant(t), counts[t.ID], grants[t.ID]
		out.UserCount, out.SupportOpen = &n, &open
		return out
	}), nil
}

// Tenant returns one organization.
func (s *PlatformService) Tenant(ctx context.Context, id uuid.UUID) (dto.Tenant, error) {
	t, err := s.store.Tenants.Get(ctx, id)
	if err != nil {
		return dto.Tenant{}, found(err, "Tenant")
	}
	rows, err := s.withCounts(ctx, []*ent.Tenant{t})
	if err != nil {
		return dto.Tenant{}, err
	}
	return rows[0], nil
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify makes a URL-safe identifier from a name.
func Slugify(name string) string {
	s := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(s) > 50 {
		s = strings.Trim(s[:50], "-")
	}
	if s == "" {
		s = "org"
	}
	return s
}

// CreateTenant registers an organization and its first admin in one transaction.
func (s *PlatformService) CreateTenant(ctx context.Context, p auth.Principal, in dto.CreateTenantRequest) (dto.Tenant, error) {
	hash, err := auth.HashPassword(in.AdminPassword)
	if err != nil {
		return dto.Tenant{}, err
	}
	var created *ent.Tenant
	err = s.store.Tx(ctx, func(tx *repository.Store) error {
		sys := tenancy.WithSystem(ctx)
		slug, err := s.freeSlug(sys, tx, in)
		if err != nil {
			return err
		}
		email := normalizeEmail(in.AdminEmail)
		taken, err := tx.Users.EmailTaken(sys, email, uuid.Nil)
		if err != nil {
			return err
		}
		if taken {
			return apperr.Field("admin_email", "This email already has an account")
		}
		if created, err = tx.Tenants.Create(ctx, slug, tenantInput(in.TenantRequest)); err != nil {
			return err
		}
		if _, err = tx.Users.Create(tenancy.WithTenant(ctx, created.ID),
			repository.UserInput{Name: in.AdminName, Email: email, Role: auth.RoleOrgAdmin}, hash); err != nil {
			return err
		}
		return record(ctx, tx, p, event{"tenant.created", "tenant", &created.ID, nil, "Registered " + created.Name})
	})
	if err != nil {
		return dto.Tenant{}, err
	}
	return s.Tenant(ctx, created.ID)
}

func (s *PlatformService) freeSlug(ctx context.Context, tx *repository.Store, in dto.CreateTenantRequest) (string, error) {
	if in.Slug != "" {
		exists, err := tx.Tenants.SlugExists(ctx, in.Slug)
		if err == nil && exists {
			err = apperr.Field("slug", "This identifier is already in use")
		}
		return in.Slug, err
	}
	root := Slugify(in.Name)
	slug := root
	for i := 2; ; i++ {
		exists, err := tx.Tenants.SlugExists(ctx, slug)
		if err != nil || !exists {
			return slug, err
		}
		slug = root + "-" + strconv.Itoa(i)
	}
}

// UpdateTenant edits contact details.
func (s *PlatformService) UpdateTenant(ctx context.Context, p auth.Principal, id uuid.UUID, in dto.TenantRequest) (dto.Tenant, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := tx.Tenants.Update(ctx, id, tenantInput(in))
		if err != nil {
			return found(err, "Tenant")
		}
		return record(ctx, tx, p, event{"tenant.updated", "tenant", &id, nil, "Updated details of " + t.Name})
	})
	if err != nil {
		return dto.Tenant{}, err
	}
	return s.Tenant(ctx, id)
}

// SetTenantStatus activates or deactivates an organization. Deactivation signs everyone out.
func (s *PlatformService) SetTenantStatus(ctx context.Context, p auth.Principal, id uuid.UUID, active bool) (dto.Tenant, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		t, err := tx.Tenants.SetStatus(ctx, id, active)
		if err != nil {
			return found(err, "Tenant")
		}
		e := event{"tenant.activated", "tenant", &id, nil, "Activated " + t.Name}
		if !active {
			e.action, e.summary = "tenant.deactivated", "Deactivated "+t.Name
			if err := tx.Sessions.RevokeTenant(tenancy.WithSystem(ctx), id); err != nil {
				return err
			}
		}
		return record(ctx, tx, p, e)
	})
	if err != nil {
		return dto.Tenant{}, err
	}
	return s.Tenant(ctx, id)
}

// SupportView opens a tenant's records read-only. It works only while the
// organization's own admin has authorized it, and the visit is written to that
// organization's history as well as the platform's.
func (s *PlatformService) SupportView(ctx context.Context, p auth.Principal, id uuid.UUID) (dto.SupportView, error) {
	var out dto.SupportView
	t, err := s.store.Tenants.Get(ctx, id)
	if err != nil {
		return out, found(err, "Tenant")
	}
	scoped := tenancy.WithTenant(ctx, id)
	grant, err := s.store.Support.Active(scoped)
	if ent.IsNotFound(err) {
		return out, apperr.Forbidden("This organization has not authorized support access")
	}
	if err != nil {
		return out, err
	}
	all := repository.Viewer{All: true}
	out.Tenant, out.Access = dto.NewTenant(t), newSupportAccess(grant)
	if out.ProjectsStatus, err = s.store.Projects.CountByStatus(scoped, all); err != nil {
		return out, err
	}
	if out.TasksStatus, err = s.store.Tasks.CountByStatus(scoped, all); err != nil {
		return out, err
	}
	projects, _, err := s.store.Projects.List(scoped, all, repository.ProjectFilter{Page: repository.Page{Number: 1, Size: 100, Sort: "name"}})
	if err != nil {
		return out, err
	}
	if out.Projects, err = withProgress(scoped, s.store, projects, auth.Principal{}); err != nil {
		return out, err
	}
	users, _, err := s.store.Users.List(scoped, repository.UserFilter{Page: repository.Page{Number: 1, Size: 100}})
	if err != nil {
		return out, err
	}
	out.Users = dto.Map(users, dto.NewUser)
	if err := record(scoped, s.store, p, event{"support.viewed", "tenant", &id, nil, "Platform support viewed this organization"}); err != nil {
		return out, err
	}
	return out, record(ctx, s.store, p, event{"support.viewed", "tenant", &id, nil, "Opened support view of " + t.Name})
}

var settingDefaults = dto.Settings{PlatformName: "ProjectSphere", SupportEmail: "support@projectsphere.local", MaxUploadMB: 10, SessionHours: 8}

// Settings returns the platform settings, with defaults for unset ones.
func (s *PlatformService) Settings(ctx context.Context) (dto.Settings, error) {
	out := settingDefaults
	stored, err := s.store.Settings.All(ctx)
	if err != nil {
		return out, err
	}
	if v := stored["platform_name"]; v != "" {
		out.PlatformName = v
	}
	if v := stored["support_email"]; v != "" {
		out.SupportEmail = v
	}
	if v, err := strconv.Atoi(stored["max_upload_mb"]); err == nil {
		out.MaxUploadMB = v
	}
	if v, err := strconv.Atoi(stored["session_hours"]); err == nil {
		out.SessionHours = v
	}
	return out, nil
}

// UpdateSettings stores the platform settings.
func (s *PlatformService) UpdateSettings(ctx context.Context, p auth.Principal, in dto.SettingsRequest) (dto.Settings, error) {
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		for key, value := range map[string]string{
			"platform_name": in.PlatformName, "support_email": normalizeEmail(in.SupportEmail),
			"max_upload_mb": strconv.Itoa(in.MaxUploadMB), "session_hours": strconv.Itoa(in.SessionHours),
		} {
			if err := tx.Settings.Set(ctx, key, value); err != nil {
				return err
			}
		}
		return record(ctx, tx, p, event{"settings.updated", "settings", nil, nil, "Changed platform settings"})
	})
	if err != nil {
		return dto.Settings{}, err
	}
	return s.Settings(ctx)
}
