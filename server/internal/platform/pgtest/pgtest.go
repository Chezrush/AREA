// Package pgtest gives each test its own PostgreSQL database (contract § 13),
// in one container started per test binary.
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
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Image is the PostgreSQL version of Compose (contract § 3).
const Image = "postgres:18-alpine"

var (
	once     sync.Once
	adminURL string
	errStart error
	seq      atomic.Int64
)

// NewURL creates an empty database and returns its connection URL.
func NewURL(tb testing.TB) string {
	tb.Helper()
	ctx := context.Background()
	once.Do(func() {
		c, err := postgres.Run(ctx, Image, postgres.WithUsername("postgres"), postgres.WithPassword("postgres"), postgres.BasicWaitStrategies())
		if err != nil {
			errStart = err
			return
		}
		adminURL, errStart = c.ConnectionString(ctx, "sslmode=disable")
	})
	if errStart != nil {
		tb.Fatalf("pgtest: start PostgreSQL: %v", errStart)
	}

	name := fmt.Sprintf("test_%d", seq.Add(1))
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		tb.Fatalf("pgtest: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		tb.Fatalf("pgtest: create database: %v", err)
	}

	u, err := url.Parse(adminURL)
	if err != nil {
		tb.Fatalf("pgtest: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

// NewPool creates an empty database and returns a pool on it, closed when the
// test ends.
func NewPool(tb testing.TB) *pgxpool.Pool {
	tb.Helper()
	pool, err := pgxpool.New(context.Background(), NewURL(tb))
	if err != nil {
		tb.Fatalf("pgtest: %v", err)
	}
	tb.Cleanup(pool.Close)
	return pool
}
