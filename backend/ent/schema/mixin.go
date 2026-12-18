package schema

import (
	"context"
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/ent/intercept"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

const tenantField = "tenant_id"

// TenantMixin marks an entity as owned by a tenant. Every read, update and
// delete is filtered by the tenant in the context, every create is stamped with
// it, and a context without a tenant is refused.
type TenantMixin struct{ mixin.Schema }

// Fields of the TenantMixin.
func (TenantMixin) Fields() []ent.Field {
	return []ent.Field{field.UUID(tenantField, uuid.UUID{}).Immutable()}
}

// Interceptors of the TenantMixin.
func (TenantMixin) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{intercept.TraverseFunc(func(ctx context.Context, q intercept.Query) error {
		scope, err := tenancy.FromContext(ctx)
		if err != nil {
			return err
		}
		switch scope.Kind {
		case tenancy.KindSystem:
			return nil
		case tenancy.KindTenant:
			q.WhereP(sql.FieldEQ(tenantField, scope.TenantID))
			return nil
		default:
			return tenancy.ErrForbidden
		}
	})}
}

// Hooks of the TenantMixin.
func (TenantMixin) Hooks() []ent.Hook {
	return []ent.Hook{tenantHook(false)}
}

// OptionalTenantMixin is for tables shared by platform and tenants (users and
// audit logs). Tenants see their own rows; the platform sees rows with no tenant.
type OptionalTenantMixin struct{ mixin.Schema }

// Fields of the OptionalTenantMixin.
func (OptionalTenantMixin) Fields() []ent.Field {
	return []ent.Field{field.UUID(tenantField, uuid.UUID{}).Optional().Nillable().Immutable()}
}

// Interceptors of the OptionalTenantMixin.
func (OptionalTenantMixin) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{intercept.TraverseFunc(func(ctx context.Context, q intercept.Query) error {
		scope, err := tenancy.FromContext(ctx)
		if err != nil {
			return err
		}
		switch scope.Kind {
		case tenancy.KindTenant:
			q.WhereP(sql.FieldEQ(tenantField, scope.TenantID))
		case tenancy.KindPlatform:
			q.WhereP(sql.FieldIsNull(tenantField))
		}
		return nil
	})}
}

// Hooks of the OptionalTenantMixin.
func (OptionalTenantMixin) Hooks() []ent.Hook {
	return []ent.Hook{tenantHook(true)}
}

type filterable interface {
	WhereP(...func(*sql.Selector))
}

func tenantHook(optional bool) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			scope, err := tenancy.FromContext(ctx)
			if err != nil {
				return nil, err
			}
			if scope.Kind == tenancy.KindSystem {
				return next.Mutate(ctx, m)
			}
			if scope.Kind == tenancy.KindPlatform && !optional {
				return nil, tenancy.ErrForbidden
			}
			if m.Op().Is(ent.OpCreate) {
				given, set := m.Field(tenantField)
				if scope.Kind == tenancy.KindPlatform {
					if set {
						return nil, tenancy.ErrForbidden
					}
					return next.Mutate(ctx, m)
				}
				if set && given != ent.Value(scope.TenantID) {
					return nil, fmt.Errorf("%w: create for another tenant", tenancy.ErrForbidden)
				}
				if err := m.SetField(tenantField, scope.TenantID); err != nil {
					return nil, err
				}
				return next.Mutate(ctx, m)
			}
			f, ok := m.(filterable)
			if !ok {
				return nil, fmt.Errorf("tenancy: %T cannot be filtered", m)
			}
			if scope.Kind == tenancy.KindPlatform {
				f.WhereP(sql.FieldIsNull(tenantField))
			} else {
				f.WhereP(sql.FieldEQ(tenantField, scope.TenantID))
			}
			return next.Mutate(ctx, m)
		})
	}
}

// ownTenantOnly lets a tenant context load only its own row of the tenants table.
func ownTenantOnly() ent.Interceptor {
	return intercept.TraverseFunc(func(ctx context.Context, q intercept.Query) error {
		scope, err := tenancy.FromContext(ctx)
		if err != nil {
			return err
		}
		if scope.Kind == tenancy.KindTenant {
			q.WhereP(sql.FieldEQ("id", scope.TenantID))
		}
		return nil
	})
}

func ownTenantHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			scope, err := tenancy.FromContext(ctx)
			if err != nil {
				return nil, err
			}
			if scope.Kind == tenancy.KindTenant {
				if m.Op().Is(ent.OpCreate | ent.OpDelete | ent.OpDeleteOne) {
					return nil, tenancy.ErrForbidden
				}
				m.(filterable).WhereP(sql.FieldEQ("id", scope.TenantID))
			}
			return next.Mutate(ctx, m)
		})
	}
}
