package database

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationLock int64 = 726194821

// Files and history rows commit together. Deployments never rebuild data.
func ApplyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	connection, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer connection.Release()
	if _, err := connection.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLock); err != nil {
		return err
	}
	defer connection.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLock)
	var legacy bool
	if err := connection.QueryRow(ctx, `SELECT to_regclass('public.users') IS NOT NULL AND to_regclass('public.schema_migrations') IS NULL`).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		return fmt.Errorf("existing schema has no migration history; refusing to rebuild or overwrite it")
	}
	if _, err := connection.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`); err != nil {
		return err
	}
	names, err := fs.Glob(Migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, path := range names {
		name := strings.TrimPrefix(path, "migrations/")
		var applied bool
		if err := connection.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, name).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		contents, err := Migrations.ReadFile(path)
		if err != nil {
			return err
		}
		if err := applyMigration(ctx, connection, name, string(contents)); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

func applyMigration(ctx context.Context, connection *pgxpool.Conn, name, sql string) error {
	tx, err := connection.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	lines := strings.Split(sql, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "BEGIN;" || trimmed == "COMMIT;" {
			lines[i] = ""
		}
	}
	if _, err := tx.Exec(ctx, strings.Join(lines, "\n")); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, name); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
