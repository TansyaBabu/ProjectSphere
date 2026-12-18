// Command projectsphere runs the API and its maintenance tasks:
//
//	projectsphere serve          start the API (default)
//	projectsphere migrate        apply pending migrations
//	projectsphere migrate-down   revert the latest migration
//	projectsphere seed           add demo organizations (development only)
package main

import (
	"context"
	stdsql "database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/app"
	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/database"
	"github.com/aurex/projectsphere/backend/internal/seed"
)

func main() {
	if err := run(); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return fmt.Errorf("LOG_LEVEL: %w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, client, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "serve":
		return serve(ctx, cfg, db, client, log)
	case "migrate":
		return migrate(ctx, db, log)
	case "migrate-down":
		name, err := database.MigrateDown(ctx, db)
		if err == nil {
			log.Info("reverted", "migration", name)
		}
		return err
	case "seed":
		if cfg.Production() {
			return errors.New("demo data is not available in production")
		}
		if err := migrate(ctx, db, log); err != nil {
			return err
		}
		a, err := app.New(cfg, db, client, log)
		if err != nil {
			return err
		}
		return seed.Run(ctx, a, log)
	}
	return fmt.Errorf("unknown command %q: use serve, migrate, migrate-down or seed", command)
}

func migrate(ctx context.Context, db *stdsql.DB, log *slog.Logger) error {
	names, err := database.MigrateUp(ctx, db)
	if err == nil {
		log.Info("database is up to date", "applied", names)
	}
	return err
}

func serve(ctx context.Context, cfg config.Config, db *stdsql.DB, client *ent.Client, log *slog.Logger) error {
	if cfg.AutoMigrate {
		if err := migrate(ctx, db, log); err != nil {
			return err
		}
	}
	a, err := app.New(cfg, db, client, log)
	if err != nil {
		return err
	}
	created, err := a.Services.Auth.EnsureSuperAdmin(ctx, cfg.SuperAdminName, cfg.SuperAdminEmail, cfg.SuperAdminPassword)
	if err != nil {
		return fmt.Errorf("create super admin: %w", err)
	}
	if created {
		log.Info("created the first super admin", "email", cfg.SuperAdminEmail)
	}
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: a.Router, ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 2 * time.Minute, WriteTimeout: 2 * time.Minute, IdleTimeout: time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("listening", "port", cfg.Port, "env", cfg.Env)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(stopCtx)
}
