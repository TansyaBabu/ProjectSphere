// Package tenancy carries the server-side identity that every database
// operation runs under. Ent interceptors and hooks (see ent/schema/mixin.go)
// read the Scope from the context and refuse to run when it is missing, so a
// forgotten filter fails closed instead of leaking another tenant's rows.
package tenancy

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNoScope is returned when a query reaches the database layer without a scope.
var ErrNoScope = errors.New("tenancy: no scope in context")

// ErrForbidden is returned when a scope may not touch tenant-owned records.
var ErrForbidden = errors.New("tenancy: scope may not access tenant-owned records")

// Kind describes who a database operation is running for.
type Kind int

const (
	// KindTenant limits every query to one tenant.
	KindTenant Kind = iota + 1
	// KindPlatform sees platform records only; tenant business data is refused.
	KindPlatform
	// KindSystem is for trusted internal code: login lookup, seeding and
	// platform-wide counts. It must never be derived from request input.
	KindSystem
)

// Scope is the identity attached to a context.
type Scope struct {
	Kind     Kind
	TenantID uuid.UUID
}

type ctxKey struct{}

// WithTenant returns a context restricted to a single tenant.
func WithTenant(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, Scope{Kind: KindTenant, TenantID: id})
}

// WithPlatform returns a context for platform administration.
func WithPlatform(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, Scope{Kind: KindPlatform})
}

// WithSystem returns a context that bypasses tenant filtering.
func WithSystem(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, Scope{Kind: KindSystem})
}

// FromContext returns the scope, or ErrNoScope if there is none.
func FromContext(ctx context.Context) (Scope, error) {
	s, ok := ctx.Value(ctxKey{}).(Scope)
	if !ok || (s.Kind == KindTenant && s.TenantID == uuid.Nil) {
		return Scope{}, ErrNoScope
	}
	return s, nil
}
