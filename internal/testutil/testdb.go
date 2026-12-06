// Package testutil provides isolated PostgreSQL databases for integration tests.
// Tests are skipped when TEST_DATABASE_URL is not set.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PAPAMICA/web-card/internal/db"
)

// RepoRoot returns the repository root (where go.mod lives).
func RepoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// Migrations returns the migration files whose name sorts at or before upTo
// ("" means all of them).
func Migrations(t testing.TB, upTo string) map[string]string {
	t.Helper()
	all, err := db.LoadMigrationsFromDir(filepath.Join(RepoRoot(), "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for k, v := range all {
		if upTo == "" || k <= upTo {
			out[k] = v
		}
	}
	return out
}

// EmptyDB creates a throw-away database and returns a pool on it.
func EmptyDB(t testing.TB) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL non défini : test d'intégration ignoré")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connexion PostgreSQL: %v", err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "webcard_t_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("CREATE DATABASE: %v", err)
	}
	u, _ := url.Parse(base)
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
		_ = admin.Close(context.Background())
	})
	return pool
}

// MigratedDB returns a database with every migration applied.
func MigratedDB(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool := EmptyDB(t)
	if err := db.Migrate(context.Background(), pool, Migrations(t, "")); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return pool
}
