// Package app assembles the application. The server and the integration tests
// both use it, so tests exercise the real wiring.
package app

import (
	"context"
	stdsql "database/sql"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/handlers"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/services"
	"github.com/aurex/projectsphere/backend/internal/storage"
)

// App is the assembled application.
type App struct {
	Services *services.Services
	Router   *gin.Engine
}

// New wires every layer over an open database.
func New(cfg config.Config, db *stdsql.DB, client *ent.Client, log *slog.Logger) (*App, error) {
	files, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return nil, err
	}
	svc := services.New(repository.New(client), auth.NewTokens(cfg.JWTSecret), files, log)
	h := handlers.New(svc, middleware.NewLimiter(cfg.LoginAttempts), func(ctx context.Context) error { return db.PingContext(ctx) })
	router, err := h.Router(cfg, log, svc.Auth)
	if err != nil {
		return nil, err
	}
	return &App{Services: svc, Router: router}, nil
}
