package repository

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/rolepermission"
	"github.com/aurex/projectsphere/backend/ent/session"
	"github.com/aurex/projectsphere/backend/ent/supportgrant"
	"github.com/aurex/projectsphere/backend/ent/tenant"
	"github.com/aurex/projectsphere/backend/ent/user"
)

func direction(desc bool) sql.OrderTermOption {
	if desc {
		return sql.OrderDesc()
	}
	return sql.OrderAsc()
}

// TenantRepo stores organizations.
type TenantRepo struct{ c *ent.Client }

// TenantFilter narrows the tenant list.
type TenantFilter struct {
	Search string
	Status string
	Page
}

// TenantInput holds the editable fields of a tenant.
type TenantInput struct {
	Name, ContactName, ContactEmail, ContactPhone, Address, Website string
}

// Create adds a tenant.
func (r *TenantRepo) Create(ctx context.Context, slug string, in TenantInput) (*ent.Tenant, error) {
	return r.c.Tenant.Create().SetSlug(slug).SetName(in.Name).SetContactName(in.ContactName).
		SetContactEmail(in.ContactEmail).SetContactPhone(in.ContactPhone).SetAddress(in.Address).
		SetWebsite(in.Website).Save(ctx)
}

// Update changes the profile of a tenant.
func (r *TenantRepo) Update(ctx context.Context, id uuid.UUID, in TenantInput) (*ent.Tenant, error) {
	return r.c.Tenant.UpdateOneID(id).SetName(in.Name).SetContactName(in.ContactName).
		SetContactEmail(in.ContactEmail).SetContactPhone(in.ContactPhone).SetAddress(in.Address).
		SetWebsite(in.Website).Save(ctx)
}

// SetStatus activates or deactivates a tenant.
func (r *TenantRepo) SetStatus(ctx context.Context, id uuid.UUID, active bool) (*ent.Tenant, error) {
	status := tenant.StatusInactive
	if active {
		status = tenant.StatusActive
	}
	return r.c.Tenant.UpdateOneID(id).SetStatus(status).Save(ctx)
}

// Get loads a tenant.
func (r *TenantRepo) Get(ctx context.Context, id uuid.UUID) (*ent.Tenant, error) {
	return r.c.Tenant.Get(ctx, id)
}

// SlugExists reports whether a slug is taken.
func (r *TenantRepo) SlugExists(ctx context.Context, slug string) (bool, error) {
	return r.c.Tenant.Query().Where(tenant.Slug(slug)).Exist(ctx)
}

// List returns one page of tenants and the total.
func (r *TenantRepo) List(ctx context.Context, f TenantFilter) ([]*ent.Tenant, int, error) {
	q := r.c.Tenant.Query()
	if f.Search != "" {
		q.Where(tenant.Or(tenant.NameContainsFold(f.Search), tenant.SlugContainsFold(f.Search),
			tenant.ContactNameContainsFold(f.Search), tenant.ContactEmailContainsFold(f.Search)))
	}
	if f.Status != "" {
		q.Where(tenant.StatusEQ(tenant.Status(f.Status)))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	d := direction(f.Desc)
	switch f.Sort {
	case "name":
		q.Order(tenant.ByName(d))
	case "status":
		q.Order(tenant.ByStatus(d), tenant.ByName())
	default:
		q.Order(tenant.ByCreatedAt(d))
	}
	items, err := q.Order(tenant.ByID()).Offset(f.offset()).Limit(f.Size).All(ctx)
	return items, total, err
}

// CountByStatus returns the number of tenants per status.
func (r *TenantRepo) CountByStatus(ctx context.Context) (map[string]int, error) {
	var rows []struct {
		Status string
		Count  int
	}
	err := r.c.Tenant.Query().GroupBy(tenant.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &rows)
	out := map[string]int{}
	for _, row := range rows {
		out[row.Status] = row.Count
	}
	return out, err
}

// UserRepo stores accounts.
type UserRepo struct{ c *ent.Client }

// UserFilter narrows the user list.
type UserFilter struct {
	Search string
	Role   string
	Active *bool
	Page
}

// UserInput holds the editable fields of a user.
type UserInput struct {
	Name, Email, Role, JobTitle, Phone string
}

// Create adds a user to the tenant in scope (or a platform user).
func (r *UserRepo) Create(ctx context.Context, in UserInput, passwordHash string) (*ent.User, error) {
	return r.c.User.Create().SetName(in.Name).SetEmail(in.Email).SetRole(user.Role(in.Role)).
		SetJobTitle(in.JobTitle).SetPhone(in.Phone).SetPasswordHash(passwordHash).Save(ctx)
}

// Update changes a user.
func (r *UserRepo) Update(ctx context.Context, id uuid.UUID, in UserInput) (*ent.User, error) {
	return r.c.User.UpdateOneID(id).SetName(in.Name).SetEmail(in.Email).SetRole(user.Role(in.Role)).
		SetJobTitle(in.JobTitle).SetPhone(in.Phone).Save(ctx)
}

// UpdateProfile changes what users may edit about themselves.
func (r *UserRepo) UpdateProfile(ctx context.Context, id uuid.UUID, name, jobTitle, phone string) (*ent.User, error) {
	return r.c.User.UpdateOneID(id).SetName(name).SetJobTitle(jobTitle).SetPhone(phone).Save(ctx)
}

// SetActive activates or deactivates a user.
func (r *UserRepo) SetActive(ctx context.Context, id uuid.UUID, active bool) (*ent.User, error) {
	return r.c.User.UpdateOneID(id).SetActive(active).Save(ctx)
}

// SetPassword replaces the password hash.
func (r *UserRepo) SetPassword(ctx context.Context, id uuid.UUID, hash string) error {
	return r.c.User.UpdateOneID(id).SetPasswordHash(hash).Exec(ctx)
}

// TouchLogin records a successful login.
func (r *UserRepo) TouchLogin(ctx context.Context, id uuid.UUID) error {
	return r.c.User.UpdateOneID(id).SetLastLoginAt(time.Now()).Exec(ctx)
}

// Get loads a user in scope.
func (r *UserRepo) Get(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.c.User.Get(ctx, id)
}

// ByEmail finds a user across all tenants. It needs a system scope.
func (r *UserRepo) ByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.c.User.Query().Where(user.Email(email)).WithTenant().Only(ctx)
}

// EmailTaken checks uniqueness across all tenants. It needs a system scope.
func (r *UserRepo) EmailTaken(ctx context.Context, email string, except uuid.UUID) (bool, error) {
	return r.c.User.Query().Where(user.Email(email), user.IDNEQ(except)).Exist(ctx)
}

// List returns one page of users and the total.
func (r *UserRepo) List(ctx context.Context, f UserFilter) ([]*ent.User, int, error) {
	q := r.c.User.Query()
	if f.Search != "" {
		q.Where(user.Or(user.NameContainsFold(f.Search), user.EmailContainsFold(f.Search), user.JobTitleContainsFold(f.Search)))
	}
	if f.Role != "" {
		q.Where(user.RoleEQ(user.Role(f.Role)))
	}
	if f.Active != nil {
		q.Where(user.Active(*f.Active))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	d := direction(f.Desc)
	switch f.Sort {
	case "email":
		q.Order(user.ByEmail(d))
	case "role":
		q.Order(user.ByRole(d), user.ByName())
	case "created_at":
		q.Order(user.ByCreatedAt(d))
	case "last_login_at":
		if f.Desc {
			q.Order(user.ByLastLoginAt(sql.OrderDesc(), sql.OrderNullsLast()))
		} else {
			q.Order(user.ByLastLoginAt(sql.OrderNullsFirst()))
		}
	default:
		q.Order(user.ByName(d))
	}
	items, err := q.Order(user.ByID()).Offset(f.offset()).Limit(f.Size).All(ctx)
	return items, total, err
}

// Count counts users in scope that match role (if given) and are active (if activeOnly).
func (r *UserRepo) Count(ctx context.Context, role string, activeOnly bool) (int, error) {
	q := r.c.User.Query()
	if role != "" {
		q.Where(user.RoleEQ(user.Role(role)))
	}
	if activeOnly {
		q.Where(user.Active(true))
	}
	return q.Count(ctx)
}

// LockAdmins locks the organization's admin rows and returns the ids of active
// ones, so two concurrent requests cannot both remove the last admin.
func (r *UserRepo) LockAdmins(ctx context.Context) ([]uuid.UUID, error) {
	admins, err := r.c.User.Query().Where(user.RoleEQ(user.RoleOrgAdmin), user.Active(true)).
		Order(user.ByID()).ForUpdate().All(ctx)
	ids := make([]uuid.UUID, len(admins))
	for i, a := range admins {
		ids[i] = a.ID
	}
	return ids, err
}

// CountPerTenant returns user totals per tenant. It needs a system scope.
func (r *UserRepo) CountPerTenant(ctx context.Context, tenants []uuid.UUID) (map[uuid.UUID]int, error) {
	var rows []struct {
		TenantID uuid.UUID `json:"tenant_id"`
		Count    int
	}
	err := r.c.User.Query().Where(user.TenantIDIn(tenants...)).GroupBy(user.FieldTenantID).Aggregate(ent.Count()).Scan(ctx, &rows)
	out := map[uuid.UUID]int{}
	for _, row := range rows {
		out[row.TenantID] = row.Count
	}
	return out, err
}

// CountInTenants counts all organization users. It needs a system scope.
func (r *UserRepo) CountInTenants(ctx context.Context) (int, error) {
	return r.c.User.Query().Where(user.TenantIDNotNil()).Count(ctx)
}

// SessionRepo stores login sessions.
type SessionRepo struct{ c *ent.Client }

// Create opens a session.
func (r *SessionRepo) Create(ctx context.Context, userID uuid.UUID, expires time.Time, ip, agent string) (*ent.Session, error) {
	if len(agent) > 300 {
		agent = agent[:300]
	}
	return r.c.Session.Create().SetUserID(userID).SetExpiresAt(expires).SetIP(ip).SetUserAgent(agent).Save(ctx)
}

// Active returns a live session with its user and tenant.
func (r *SessionRepo) Active(ctx context.Context, id, userID uuid.UUID) (*ent.Session, error) {
	return r.c.Session.Query().
		Where(session.ID(id), session.UserID(userID), session.RevokedAtIsNil(), session.ExpiresAtGT(time.Now())).
		WithUser(func(q *ent.UserQuery) { q.WithTenant() }).Only(ctx)
}

// Revoke ends one session.
func (r *SessionRepo) Revoke(ctx context.Context, id uuid.UUID) error {
	return r.c.Session.Update().Where(session.ID(id), session.RevokedAtIsNil()).SetRevokedAt(time.Now()).Exec(ctx)
}

// RevokeUser ends every session of a user except one (uuid.Nil for none).
func (r *SessionRepo) RevokeUser(ctx context.Context, userID, except uuid.UUID) error {
	return r.c.Session.Update().Where(session.UserID(userID), session.IDNEQ(except), session.RevokedAtIsNil()).
		SetRevokedAt(time.Now()).Exec(ctx)
}

// RevokeTenant ends every session of a tenant's users.
func (r *SessionRepo) RevokeTenant(ctx context.Context, tenantID uuid.UUID) error {
	return r.c.Session.Update().Where(session.HasUserWith(user.TenantID(tenantID)), session.RevokedAtIsNil()).
		SetRevokedAt(time.Now()).Exec(ctx)
}

// PermissionRepo stores per-tenant changes to role permissions.
type PermissionRepo struct{ c *ent.Client }

// Overrides returns the stored changes; role "" means all roles.
func (r *PermissionRepo) Overrides(ctx context.Context, role string) ([]*ent.RolePermission, error) {
	q := r.c.RolePermission.Query()
	if role != "" {
		q.Where(rolepermission.RoleEQ(rolepermission.Role(role)))
	}
	return q.All(ctx)
}

// Replace swaps all stored changes for the given ones. Call it in a transaction.
func (r *PermissionRepo) Replace(ctx context.Context, changes map[string]map[string]bool) error {
	if _, err := r.c.RolePermission.Delete().Exec(ctx); err != nil {
		return err
	}
	for role, perms := range changes {
		for perm, allowed := range perms {
			if err := r.c.RolePermission.Create().SetRole(rolepermission.Role(role)).
				SetPermission(perm).SetAllowed(allowed).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// SupportRepo stores support access grants.
type SupportRepo struct{ c *ent.Client }

func liveGrant(q *ent.SupportGrantQuery) *ent.SupportGrantQuery {
	return q.Where(supportgrant.RevokedAtIsNil(), supportgrant.ExpiresAtGT(time.Now())).
		Order(supportgrant.ByExpiresAt(sql.OrderDesc()))
}

// Create adds a grant.
func (r *SupportRepo) Create(ctx context.Context, by uuid.UUID, reason string, expires time.Time) (*ent.SupportGrant, error) {
	return r.c.SupportGrant.Create().SetGrantedBy(by).SetReason(reason).SetExpiresAt(expires).Save(ctx)
}

// Active returns the live grant of the tenant in scope.
func (r *SupportRepo) Active(ctx context.Context) (*ent.SupportGrant, error) {
	return liveGrant(r.c.SupportGrant.Query()).WithGranter().First(ctx)
}

// RevokeAll ends every live grant of the tenant in scope.
func (r *SupportRepo) RevokeAll(ctx context.Context) (int, error) {
	return r.c.SupportGrant.Update().Where(supportgrant.RevokedAtIsNil(), supportgrant.ExpiresAtGT(time.Now())).
		SetRevokedAt(time.Now()).Save(ctx)
}

// ActiveTenants returns which of the given tenants have a live grant. It needs a system scope.
func (r *SupportRepo) ActiveTenants(ctx context.Context, tenants []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := liveGrant(r.c.SupportGrant.Query().Where(supportgrant.TenantIDIn(tenants...))).All(ctx)
	out := map[uuid.UUID]bool{}
	for _, g := range rows {
		out[g.TenantID] = true
	}
	return out, err
}
