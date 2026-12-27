// Package pgtest gives each test its own PostgreSQL database (contract § 13),
// in one container started per test binary. The server has its own: authkit imports nothing
// from it.
package pgtest

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

// Image is the PostgreSQL version of Compose (contract § 3).
const Image = "postgres:18-alpine"

var (
	once     sync.Once
	adminURL string
	startErr error
	seq      atomic.Int64
)

// NewURL creates an empty database and returns its connection URL.
func NewURL(t testing.TB) string {
	t.Helper()
	ctx := context.Background()
	once.Do(func() {
		c, err := postgres.Run(ctx, Image, postgres.WithUsername("postgres"), postgres.WithPassword("postgres"), postgres.BasicWaitStrategies())
		if err != nil {
			startErr = err
			return
		}
		adminURL, startErr = c.ConnectionString(ctx, "sslmode=disable")
	})
	if startErr != nil {
		t.Fatalf("pgtest: start PostgreSQL: %v", startErr)
	}

	name := fmt.Sprintf("test_%d", seq.Add(1))
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("pgtest: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("pgtest: create database: %v", err)
	}

	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("pgtest: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

// NewPool creates an empty database and returns a pool on it, closed when the
// test ends.
func NewPool(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), NewURL(t))
	if err != nil {
		t.Fatalf("pgtest: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// NewMigratedPool is NewPool with the tables of authkit.
func NewMigratedPool(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool := NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("pgtest: goose: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("pgtest: up: %v", err)
	}
	return pool
}
