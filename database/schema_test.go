package database_test

import (
	"context"
	"testing"

	"e-commerce-backend/database"
	"e-commerce-backend/database/testdb"
)

func TestMigrationsCanRunTwiceWithoutLosingData(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	if err := database.ApplyMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users(name,email,password_hash) VALUES('Owner','owner@migration.test','test')`); err != nil {
		t.Fatal(err)
	}
	if err := database.ApplyMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("migration rerun lost data")
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 16 {
		t.Fatalf("recorded %d migrations, want 16", count)
	}
}

func TestMigrationsRefuseUntrackedExistingSchema(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users(name,email,password_hash) VALUES('Owner','owner@legacy.test','test')`); err != nil {
		t.Fatal(err)
	}
	if err := database.ApplyMigrations(ctx, pool); err == nil {
		t.Fatal("untracked schema should require operator repair")
	}
	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if count != 1 {
		t.Fatal("existing users were changed")
	}
}

func TestFailedMigrationRollsBackItsDDLAndHistory(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public; CREATE TABLE order_items(sentinel TEXT)`); err != nil {
		t.Fatal(err)
	}
	if err := database.ApplyMigrations(ctx, pool); err == nil {
		t.Fatal("conflicting migration should fail")
	}
	var ordersExist bool
	pool.QueryRow(ctx, `SELECT to_regclass('public.orders') IS NOT NULL`).Scan(&ordersExist)
	if ordersExist {
		t.Fatal("failed migration left partial tables")
	}
	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name LIKE '005_%'`).Scan(&count)
	if count != 0 {
		t.Fatal("failed migration was recorded")
	}
}
