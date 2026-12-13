package migrate_test

import (
	"log/slog"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

func TestUpNeedsADatabaseURL(t *testing.T) {
	if err := migrate.Up(t.Context(), "", nil, slog.New(slog.DiscardHandler)); err == nil {
		t.Fatal("Up() without a URL = nil")
	}
}

func TestUpWithoutMigrationStillChecksTheConnection(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	if err := migrate.Up(t.Context(), pgtest.NewURL(t), nil, logger); err != nil {
		t.Fatalf("Up() = %v", err)
	}
	if err := migrate.Up(t.Context(), "postgres://nobody:wrong@127.0.0.1:1/none", nil, logger); err == nil {
		t.Fatal("Up() on an unreachable database = nil")
	}
}

func TestUpAppliesEachMigrationOnce(t *testing.T) {
	url := pgtest.NewURL(t)
	files := fstest.MapFS{
		"20260101000000_init.sql": {Data: []byte("-- +goose Up\nCREATE TABLE things (id int);\n-- +goose Down\nDROP TABLE things;\n")},
	}
	for range 2 {
		if err := migrate.Up(t.Context(), url, files, slog.New(slog.DiscardHandler)); err != nil {
			t.Fatalf("Up() = %v", err)
		}
	}
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(t.Context()) }()
	if _, err := conn.Exec(t.Context(), "SELECT id FROM things"); err != nil {
		t.Fatalf("the table was not created: %v", err)
	}
}
