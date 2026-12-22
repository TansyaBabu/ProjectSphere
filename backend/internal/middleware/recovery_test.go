package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// A crash in a handler becomes a clean 500 answer and is logged, and nothing about it reaches the client.
func TestPanicBecomesServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logged strings.Builder
	r := gin.New()
	r.Use(RequestID(), Recovery(slog.New(slog.NewTextHandler(&logged, nil))))
	r.GET("/", func(*gin.Context) { panic("secret internal detail") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("got %d", w.Code)
	}
	var out struct {
		Error struct {
			Code      string
			RequestID string `json:"request_id"`
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Error.Code != "internal" || out.Error.RequestID == "" {
		t.Errorf("body: %s", w.Body)
	}
	if strings.Contains(w.Body.String(), "secret") {
		t.Error("the panic text reached the client")
	}
	if !strings.Contains(logged.String(), "secret internal detail") {
		t.Error("the panic was not logged")
	}
}

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.GET("/*any", func(c *gin.Context) { c.Status(http.StatusOK) })
	for path, csp := range map[string]bool{"/api/v1/projects": true, "/swagger/index.html": false} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		h := w.Header()
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s: %v", path, h)
		}
		if (h.Get("Content-Security-Policy") != "") != csp {
			t.Errorf("%s: content security policy %q", path, h.Get("Content-Security-Policy"))
		}
	}
}
