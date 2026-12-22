// Package middleware holds the cross-cutting HTTP steps: request ids, logging,
// error rendering, CORS, authentication and role checks.
package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/time/rate"

	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/tenancy"
)

const (
	requestIDKey = "request_id"
	principalKey = "principal"
)

// RequestID tags each request, so a user-visible error can be found in the logs.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewString()
		c.Set(requestIDKey, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// Logger writes one structured line per request. It never logs bodies, tokens or query strings.
func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		attrs := []any{"request_id", c.GetString(requestIDKey), "method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds(), "ip", c.ClientIP()}
		if p, ok := Principal(c); ok {
			attrs = append(attrs, "user_id", p.UserID, "tenant_id", p.TenantID)
		}
		level := slog.LevelInfo
		if c.Writer.Status() >= 500 {
			level = slog.LevelError
		}
		log.Log(c.Request.Context(), level, "request", attrs...)
	}
}

// Recovery turns a panic into a 500 response.
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, v any) {
		log.Error("panic", "request_id", c.GetString(requestIDKey), "panic", v, "stack", string(debug.Stack()))
		render(c, &apperr.Error{Status: http.StatusInternalServerError, Code: "internal", Message: "Something went wrong on the server"})
	})
}

// Errors renders the error a handler reported. Unknown errors are logged and hidden.
func Errors(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err
		var app *apperr.Error
		var pg *pgconn.PgError
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &app):
		case errors.Is(err, context.Canceled) || errors.Is(c.Request.Context().Err(), context.Canceled):
			// The client went away. The database driver may report that as a broken
			// connection, so the request itself is asked too.
			app = &apperr.Error{Status: 499, Code: "canceled", Message: "The request was canceled"}
		case errors.As(err, &tooBig):
			app = apperr.TooLarge("The request is too large")
		case errors.As(err, &pg) && pg.Code == "23505": // unique_violation, from two requests racing
			app = apperr.Conflict("This value is already in use")
		case errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "23514"): // foreign key or check
			log.Warn("constraint violation", "request_id", c.GetString(requestIDKey), "constraint", pg.ConstraintName)
			app = apperr.Conflict("This change conflicts with related records")
		case errors.Is(err, tenancy.ErrForbidden):
			log.Error("tenant scope violation blocked", "request_id", c.GetString(requestIDKey), "error", err)
			app = apperr.Forbidden("You do not have access to this")
		default:
			log.Error("unhandled error", "request_id", c.GetString(requestIDKey), "error", err)
			app = &apperr.Error{Status: http.StatusInternalServerError, Code: "internal", Message: "Something went wrong on the server"}
		}
		render(c, app)
	}
}

func render(c *gin.Context, e *apperr.Error) {
	body := gin.H{"code": e.Code, "message": e.Message, "request_id": c.GetString(requestIDKey)}
	if len(e.Fields) > 0 {
		body["fields"] = e.Fields
	}
	c.AbortWithStatusJSON(e.Status, gin.H{"error": body})
}

// SecurityHeaders sets defensive response headers.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		if !strings.HasPrefix(c.Request.URL.Path, "/swagger") {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			h.Set("Cache-Control", "no-store")
		}
		c.Next()
	}
}

// CORS allows the configured origins only.
func CORS(origins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		c.Header("Vary", "Origin")
		if origin != "" && slices.Contains(origins, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Expose-Headers", "Content-Disposition, X-Request-ID")
			c.Header("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// Authenticator resolves a bearer token to a principal and a tenant-scoped context.
type Authenticator interface {
	Authenticate(ctx context.Context, token, ip string) (auth.Principal, context.Context, error)
}

// Authenticate requires a valid session. It is the only place where a request
// gets its tenant scope, and the scope comes from the user's database row.
func Authenticate(a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			fail(c, apperr.Unauthorized("Sign in to continue"))
			return
		}
		p, ctx, err := a.Authenticate(c.Request.Context(), token, c.ClientIP())
		if err != nil {
			fail(c, err)
			return
		}
		c.Set(principalKey, p)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// RequireRole lets only the given roles through.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if p, ok := Principal(c); !ok || !slices.Contains(roles, p.Role) {
			fail(c, apperr.Forbidden("Your role does not have access to this"))
			return
		}
		c.Next()
	}
}

// RequireDirectory lets those through who pick people for projects: admins,
// project managers and anyone given the permission to create or staff projects.
func RequireDirectory() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := Principal(c)
		if !ok || (p.Role != auth.RoleOrgAdmin && p.Role != auth.RoleProjectManager && !p.Can(auth.ProjectCreate) && !p.Can(auth.MemberManage)) {
			fail(c, apperr.Forbidden("Your role does not have access to this"))
			return
		}
		c.Next()
	}
}

// Principal returns the signed-in user of a request.
func Principal(c *gin.Context) (auth.Principal, bool) {
	v, _ := c.Get(principalKey)
	p, ok := v.(auth.Principal)
	return p, ok
}

func fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

// Limiter slows down password guessing. It is kept in memory, so with several
// API instances each one counts on its own.
type Limiter struct {
	mu      sync.Mutex
	perMin  int
	clients map[string]*client
}

type client struct {
	limiter *rate.Limiter
	seen    time.Time
}

// NewLimiter allows perMinute attempts per key.
func NewLimiter(perMinute int) *Limiter {
	return &Limiter{perMin: perMinute, clients: map[string]*client{}}
}

// Allow reports whether another attempt is allowed for key.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.clients) > 10_000 {
		for k, v := range l.clients {
			if now.Sub(v.seen) > 2*time.Minute {
				delete(l.clients, k)
			}
		}
	}
	v, ok := l.clients[key]
	if !ok {
		v = &client{limiter: rate.NewLimiter(rate.Limit(float64(l.perMin)/60), l.perMin)}
		l.clients[key] = v
	}
	v.seen = now
	return v.limiter.Allow()
}
