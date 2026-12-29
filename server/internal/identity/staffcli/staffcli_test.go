package staffcli_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"

	"github.com/Chezrush/AREA/server/internal/identity/staffcli"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

func newStore(t *testing.T) (*pgxpool.Pool, *postgres.Store) {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	return pool, postgres.New(pool)
}

func register(t *testing.T, pool *pgxpool.Pool, email string, confirmed bool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		"INSERT INTO users (id, email, password_hash, email_confirmed_at) VALUES ($1, $2, 'hash', CASE WHEN $3 THEN now() END)",
		uuid.NewV7().String(), email, confirmed); err != nil {
		t.Fatal(err)
	}
}

// The steps share one database and follow each other.
func TestRun(t *testing.T) {
	pool, store := newStore(t)
	register(t, pool, "ada@example.org", true)
	register(t, pool, "bob@example.org", true)
	register(t, pool, "eve@example.org", false)

	steps := []struct {
		args    string
		output  string // of a success
		refusal string // part of the error of a failure
	}{
		{args: "transfer-owner ada@example.org", refusal: "use set-owner"},
		{args: "set-owner nobody@example.org", refusal: "register it first"},
		{args: "set-owner eve@example.org", refusal: "not confirmed"},
		{args: "grant eve@example.org admin", refusal: "not confirmed"},
		{args: "set-owner ADA@example.org", output: "ada@example.org holds: [owner]\n"},
		{args: "set-owner ada@example.org", output: "ada@example.org holds: [owner]\n"},
		{args: "set-owner bob@example.org", refusal: "use transfer-owner"},
		{args: "grant bob@example.org owner", refusal: "transfer-owner only"},
		{args: "revoke ada@example.org owner", refusal: "transfer-owner only"},
		{args: "grant bob@example.org root", refusal: `unknown role "root"`},
		{args: "grant bob@example.org admin", output: "bob@example.org holds: [admin]\n"},
		{args: "grant bob@example.org dev", output: "bob@example.org holds: [admin dev]\n"},
		{args: "revoke bob@example.org admin", output: "bob@example.org holds: [dev]\n"},
		{args: "transfer-owner bob@example.org", output: "bob@example.org holds: [dev owner]\n"},
		{args: "grant ada@example.org support", output: "ada@example.org holds: [support]\n"},
		{args: "revoke ada@example.org support", output: "ada@example.org holds: []\n"},
		{args: "grant ada@example.org support", output: "ada@example.org holds: [support]\n"},
		{args: "", refusal: "usage:"},
		{args: "set-owner", refusal: "usage:"},
		{args: "set-owner ada@example.org admin", refusal: "usage:"},
		{args: "grant ada@example.org", refusal: "usage:"},
		{args: "promote ada@example.org", refusal: "usage:"},
	}
	for _, step := range steps {
		var out strings.Builder
		err := staffcli.Run(context.Background(), strings.Fields(step.args), store, clock.System{}, &out)
		switch {
		case step.refusal == "" && (err != nil || out.String() != step.output):
			t.Errorf("staff %s: %q, %v, want %q", step.args, out.String(), err, step.output)
		case step.refusal != "" && (err == nil || !strings.Contains(err.Error(), step.refusal) || out.Len() != 0):
			t.Errorf("staff %s: %q, %v, want an error with %q", step.args, out.String(), err, step.refusal)
		}
	}
}

func TestRunReportsAStoreFailure(t *testing.T) {
	pool, store := newStore(t)
	pool.Close()
	var out strings.Builder
	err := staffcli.Run(context.Background(), []string{"set-owner", "ada@example.org"}, store, clock.System{}, &out)
	if err == nil || errors.Is(err, storage.ErrNotFound) || !strings.Contains(err.Error(), "find ada@example.org") {
		t.Fatalf("Run() = %v, want the failure of the store", err)
	}
}

func TestAFirstRoleSaysWhatItRemoved(t *testing.T) {
	pool, store := newStore(t)
	register(t, pool, "ada@example.org", true)
	for _, insert := range []string{
		"INSERT INTO totp_credentials (user_id, secret_sealed, key_id) SELECT id, 's', 'k' FROM users",
		"INSERT INTO recovery_codes (id, user_id, code_hash) SELECT gen_random_uuid(), id, 'h' FROM users",
		"INSERT INTO sessions (id, user_id, token_hash, expires_at) SELECT gen_random_uuid(), id, sha256('t'), now() FROM users",
	} {
		if _, err := pool.Exec(context.Background(), insert); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := staffcli.Run(context.Background(), []string{"set-owner", "ada@example.org"}, store, clock.System{}, &out); err != nil {
		t.Fatal(err)
	}
	const want = "ada@example.org holds: [owner]\nremoved: the authenticator application, 1 recovery codes, 1 sessions\n"
	if out.String() != want {
		t.Fatalf("output = %q", out.String())
	}
}
