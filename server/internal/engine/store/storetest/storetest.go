// Package storetest gives tests a fresh database with the engine schema.
package storetest

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/engine/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

// NewPool returns a pool on a new database where every engine migration ran.
func NewPool(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("storetest: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("storetest: migrate: %v", err)
	}
	return pool
}
