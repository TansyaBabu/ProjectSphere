// Package database opens PostgreSQL and applies the versioned SQL migrations.
package database

import (
	"context"
	stdsql "database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the pgx driver

	"github.com/aurex/projectsphere/backend/ent"
	_ "github.com/aurex/projectsphere/backend/ent/runtime" // registers hooks and interceptors
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const lockID = 727_001_994 // arbitrary advisory lock, so two instances never migrate at once

// Open connects to PostgreSQL and returns the pool with an Ent client on top.
func Open(ctx context.Context, url string) (*stdsql.DB, *ent.Client, error) {
	db, err := stdsql.Open("pgx", url)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("reach database: %w", err)
	}
	return db, ent.NewClient(ent.Driver(sql.OpenDB(dialect.Postgres, db))), nil
}

// MigrateUp applies every migration that has not run yet and returns their names.
func MigrateUp(ctx context.Context, db *stdsql.DB) ([]string, error) {
	var done []string
	err := locked(ctx, db, func(conn *stdsql.Conn) error {
		names, err := versions()
		if err != nil {
			return err
		}
		for _, name := range names {
			var exists bool
			if err := conn.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&exists); err != nil {
				return err
			}
			if exists {
				continue
			}
			if err := apply(ctx, conn, name, "up", `INSERT INTO schema_migrations (version) VALUES ($1)`); err != nil {
				return err
			}
			done = append(done, name)
		}
		return nil
	})
	return done, err
}

// MigrateDown reverts the most recent migration and returns its name.
func MigrateDown(ctx context.Context, db *stdsql.DB) (string, error) {
	var name string
	err := locked(ctx, db, func(conn *stdsql.Conn) error {
		err := conn.QueryRowContext(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&name)
		if err == stdsql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		return apply(ctx, conn, name, "down", `DELETE FROM schema_migrations WHERE version = $1`)
	})
	return name, err
}

func versions() ([]string, error) {
	files, err := fs.Glob(migrationFiles, "migrations/*.up.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	for i, f := range files {
		files[i] = strings.TrimSuffix(strings.TrimPrefix(f, "migrations/"), ".up.sql")
	}
	return files, nil
}

func apply(ctx context.Context, conn *stdsql.Conn, name, direction, record string) error {
	body, err := migrationFiles.ReadFile("migrations/" + name + "." + direction + ".sql")
	if err != nil {
		return err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return fmt.Errorf("migration %s (%s): %w", name, direction, err)
	}
	if _, err := tx.ExecContext(ctx, record, name); err != nil {
		return err
	}
	return tx.Commit()
}

func locked(ctx context.Context, db *stdsql.DB, fn func(*stdsql.Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, lockID); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, lockID) }()
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	return fn(conn)
}
