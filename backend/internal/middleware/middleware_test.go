package middleware

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLimiter(t *testing.T) {
	l := NewLimiter(3)
	for i := range 3 {
		if !l.Allow("a") {
			t.Fatalf("attempt %d refused", i+1)
		}
	}
	if l.Allow("a") {
		t.Error("fourth attempt allowed")
	}
	if !l.Allow("b") {
		t.Error("another key must have its own budget")
	}
}

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS([]string{"https://good.test"}))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for origin, want := range map[string]string{"https://good.test": "https://good.test", "https://evil.test": ""} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: got %q", origin, got)
		}
	}
}

// A client that disconnects must not look like a server fault in the logs.
func TestDisconnectedClientIsNotAServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Errors(slog.New(slog.NewTextHandler(io.Discard, nil))))
	r.GET("/", func(c *gin.Context) { _ = c.Error(errors.New("driver: bad connection")) })
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	for want, ctx := range map[int]context.Context{499: gone, http.StatusInternalServerError: context.Background()} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
		if w.Code != want {
			t.Errorf("got %d, want %d", w.Code, want)
		}
	}
}
