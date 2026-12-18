// Package database owns the PostgreSQL pool and the migration runner.
package database

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"employee-support-portal/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier is satisfied by *pgxpool.Pool and pgx.Tx so repositories work in or out of a transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 15
	cfg.MaxConnLifetime = time.Hour
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func migrationNames(suffix string) ([]string, error) {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), suffix) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func ensureTable(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(100) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	return err
}

func versionOf(file string) string {
	return strings.TrimSuffix(strings.TrimSuffix(file, ".up.sql"), ".down.sql")
}

// MigrateUp applies all pending migrations, each in its own transaction.
func MigrateUp(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	if err := ensureTable(ctx, pool); err != nil {
		return nil, err
	}
	names, err := migrationNames(".up.sql")
	if err != nil {
		return nil, err
	}
	var applied []string
	for _, n := range names {
		v := versionOf(n)
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, v).Scan(&exists); err != nil {
			return applied, err
		}
		if exists {
			continue
		}
		sqlText, _ := migrations.FS.ReadFile(n)
		tx, err := pool.Begin(ctx)
		if err != nil {
			return applied, err
		}
		if _, err := tx.Exec(ctx, string(sqlText)); err != nil {
			_ = tx.Rollback(ctx)
			return applied, fmt.Errorf("migration %s: %w", n, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, v); err != nil {
			_ = tx.Rollback(ctx)
			return applied, err
		}
		if err := tx.Commit(ctx); err != nil {
			return applied, err
		}
		applied = append(applied, v)
	}
	return applied, nil
}

// MigrateDown reverts the most recently applied migration.
func MigrateDown(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	if err := ensureTable(ctx, pool); err != nil {
		return "", err
	}
	var v string
	err := pool.QueryRow(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&v)
	if err == pgx.ErrNoRows {
		return "", nil
	} else if err != nil {
		return "", err
	}
	sqlText, err := migrations.FS.ReadFile(v + ".down.sql")
	if err != nil {
		return "", fmt.Errorf("no down file for %s", v)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, string(sqlText)); err != nil {
		_ = tx.Rollback(ctx)
		return "", err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version=$1`, v); err != nil {
		_ = tx.Rollback(ctx)
		return "", err
	}
	return v, tx.Commit(ctx)
}
