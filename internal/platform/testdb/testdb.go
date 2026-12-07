// Package testdb gives integration tests a real Postgres database.
package testdb

import (
	"context"
	"errors"
	"testing"

	"github.com/Tahsin005/social-network/internal/platform/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The Compose Postgres (make up). Tests get a database of their own, never the one the API uses
const (
	adminURL = "postgres://socialnetwork:socialnetwork@localhost:5432/socialnetwork?sslmode=disable&connect_timeout=5"
	testURL  = "postgres://socialnetwork:socialnetwork@localhost:5432/socialnetwork_test?sslmode=disable&connect_timeout=5"
)

// New returns a pool on socialnetwork_test, migrated, with every table empty
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to postgres (did you run make up?): %v", err)
	}
	defer admin.Close(ctx)

	_, err = admin.Exec(ctx, `create database socialnetwork_test`)
	var pgErr *pgconn.PgError
	if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == "42P04") { // duplicate_database
		t.Fatalf("create socialnetwork_test: %v", err)
	}

	if err := postgres.Migrate(testURL); err != nil {
		t.Fatalf("migrate socialnetwork_test: %v", err)
	}

	pool, err := postgres.Connect(ctx, testURL)
	if err != nil {
		t.Fatalf("connect to socialnetwork_test: %v", err)
	}
	t.Cleanup(pool.Close)
	
	if _, err := pool.Exec(ctx, `truncate users, posts, follows restart identity`); err != nil {
		t.Fatalf("empty the tables: %v", err)
	}
	return pool
}