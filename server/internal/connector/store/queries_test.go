// Package store_test checks the connector queries and constraints on a real PostgreSQL.
package store_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/store"
	"github.com/Chezrush/AREA/server/internal/connector/store/db"
	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

var now = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func newQueries(t *testing.T) (*pgxpool.Pool, *db.Queries) {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	return pool, db.New(pool)
}

func newID() pgtype.UUID { return pgtype.UUID{Bytes: uuid.NewV7(), Valid: true} }

func at(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func connect(t *testing.T, q *db.Queries, userID pgtype.UUID, account string) db.Connection {
	t.Helper()
	connection, err := q.UpsertConnection(context.Background(), db.UpsertConnectionParams{
		ID:           newID(),
		UserID:       userID,
		ProviderID:   "github",
		AccountID:    pgtype.Text{String: "id-of-" + account, Valid: true},
		AccountLabel: pgtype.Text{String: account, Valid: true},
		Scopes:       []string{"repo"},
		Now:          at(now),
	})
	if err != nil {
		t.Fatalf("upsert connection: %v", err)
	}
	return connection
}

// The acceptance criterion of the schema: a dump of the database gives no usable token.
func TestTokensAreOnlyCiphertextInTheDatabase(t *testing.T) {
	const plainAccess, plainRefresh = "access-value-in-clear", "refresh-value-in-clear"
	ctx := context.Background()
	pool, q := newQueries(t)
	envelope, err := crypto.NewEnvelope(bytes.Repeat([]byte{7}, crypto.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	userID := newID()
	connection := connect(t, q, userID, "octocat")
	accessAAD := aad.AccessToken(connection.ID.Bytes)
	refreshAAD := aad.RefreshToken(connection.ID.Bytes)
	if err := q.SaveTokens(ctx, db.SaveTokensParams{
		ConnectionID: connection.ID,
		KeyID:        envelope.KeyID(),
		AccessToken:  envelope.Seal([]byte(plainAccess), accessAAD),
		RefreshToken: envelope.Seal([]byte(plainRefresh), refreshAAD),
		Now:          at(now),
	}); err != nil {
		t.Fatalf("save tokens: %v", err)
	}

	rows, err := pool.Query(ctx, `SELECT access_token, refresh_token, row_to_json(connection_tokens)::text FROM connection_tokens`)
	if err != nil {
		t.Fatal(err)
	}
	var access, refresh []byte
	var dump string
	if _, err := pgx.ForEachRow(rows, []any{&access, &refresh, &dump}, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{plainAccess, plainRefresh} {
		if bytes.Contains(access, []byte(secret)) || bytes.Contains(refresh, []byte(secret)) || strings.Contains(dump, secret) {
			t.Fatalf("%q is readable in the database", secret)
		}
	}

	stored, err := q.GetTokens(ctx, db.GetTokensParams{UserID: userID, ProviderID: "github"})
	if err != nil {
		t.Fatalf("get tokens: %v", err)
	}
	got, err := envelope.Open(stored.AccessToken, accessAAD)
	if err != nil || string(got) != plainAccess || stored.KeyID != envelope.KeyID() {
		t.Fatalf("stored access token = %q, %v, key %q", got, err, stored.KeyID)
	}
	// A refresh token moved to the access token column does not open there.
	if _, err := envelope.Open(stored.RefreshToken, accessAAD); !errors.Is(err, crypto.ErrDecrypt) {
		t.Fatalf("refresh token opened as an access token: %v", err)
	}
	if _, err := q.GetTokens(ctx, db.GetTokensParams{UserID: newID(), ProviderID: "github"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tokens of another user = %v, want no row", err)
	}
}

func TestConnectingAgainKeepsOneConnection(t *testing.T) {
	ctx := context.Background()
	pool, q := newQueries(t)
	userID := newID()
	first := connect(t, q, userID, "octocat")
	if _, err := pool.Exec(ctx, `UPDATE connections SET status = 'needs_reauth'`); err != nil {
		t.Fatal(err)
	}

	again := connect(t, q, userID, "hubot")
	if again.ID != first.ID || again.Status != "connected" || again.AccountLabel.String != "hubot" {
		t.Fatalf("second connection = %s %q %q, want %s connected hubot", again.ID, again.Status, again.AccountLabel.String, first.ID)
	}
	if again.AccountID.String != "id-of-hubot" {
		t.Fatalf("account id = %q, want the one of the second account", again.AccountID.String)
	}
}

// A provider may not say which scopes it granted.
func TestConnectionWithoutScopes(t *testing.T) {
	_, q := newQueries(t)
	connection, err := q.UpsertConnection(context.Background(), db.UpsertConnectionParams{
		ID: newID(), UserID: newID(), ProviderID: "github", Now: at(now),
	})
	if err != nil || len(connection.Scopes) != 0 {
		t.Fatalf("UpsertConnection() = %v, %v, want no scope", connection.Scopes, err)
	}
}

func TestDeletingAConnectionDeletesItsTokens(t *testing.T) {
	ctx := context.Background()
	pool, q := newQueries(t)
	connection := connect(t, q, newID(), "octocat")
	if err := q.SaveTokens(ctx, db.SaveTokensParams{ConnectionID: connection.ID, KeyID: "k", AccessToken: []byte("sealed"), Now: at(now)}); err != nil {
		t.Fatalf("save tokens: %v", err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM connections WHERE id = $1`, connection.ID); err != nil {
		t.Fatal(err)
	}
	var tokens int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM connection_tokens`).Scan(&tokens); err != nil || tokens != 0 {
		t.Fatalf("tokens left = %d, %v", tokens, err)
	}
}

func TestOAuthStateWorksOnceAndExpires(t *testing.T) {
	ctx := context.Background()
	_, q := newQueries(t)
	userID := newID()
	hash := func(state string) []byte {
		sum := sha256.Sum256([]byte(state))
		return sum[:]
	}
	for state, expiry := range map[string]time.Time{"live": now.Add(time.Minute), "expired": now} {
		if err := q.CreateOAuthState(ctx, db.CreateOAuthStateParams{
			ID: newID(), StateHash: hash(state), UserID: userID, ProviderID: "github", ExpiresAt: at(expiry),
		}); err != nil {
			t.Fatalf("create state %s: %v", state, err)
		}
	}

	// The callback of someone else neither completes nor uses up the flow.
	if _, err := q.ConsumeOAuthState(ctx, db.ConsumeOAuthStateParams{StateHash: hash("live"), UserID: newID(), Now: at(now)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("ConsumeOAuthState(another user) = %v, want no row", err)
	}
	consumed, err := q.ConsumeOAuthState(ctx, db.ConsumeOAuthStateParams{StateHash: hash("live"), UserID: userID, Now: at(now)})
	if err != nil || consumed.UserID != userID || consumed.ProviderID != "github" {
		t.Fatalf("ConsumeOAuthState() = %+v, %v", consumed, err)
	}
	for _, state := range []string{"live", "expired", "never created"} {
		if _, err := q.ConsumeOAuthState(ctx, db.ConsumeOAuthStateParams{StateHash: hash(state), UserID: userID, Now: at(now)}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("ConsumeOAuthState(%s) = %v, want no row", state, err)
		}
	}
}

// A provider that rotates refresh tokens must not lose its answer to a deadline.
func TestARefreshIsStoredAfterItsDeadline(t *testing.T) {
	pool, q := newQueries(t)
	userID := newID()
	connection := connect(t, q, userID, "octocat")
	if err := q.SaveTokens(context.Background(), db.SaveTokensParams{ConnectionID: connection.ID, KeyID: "k", AccessToken: []byte("old"), Now: at(now)}); err != nil {
		t.Fatalf("save tokens: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := store.New(pool, 5*time.Second).Refresh(ctx, userID.Bytes, "github", now, func(app.Stored) (app.Update, error) {
		cancel()
		return app.Update{Tokens: &app.Tokens{KeyID: "k", Access: []byte("new")}}, nil
	})
	if err != nil {
		t.Fatalf("Refresh(): %v", err)
	}
	tokens, err := q.GetTokens(context.Background(), db.GetTokensParams{UserID: userID, ProviderID: "github"})
	if err != nil || string(tokens.AccessToken) != "new" {
		t.Fatalf("GetTokens() = %q, %v", tokens.AccessToken, err)
	}
}

// Connections lost before the reason was kept get one, as of their last change.
func TestStatusMigrationKeepsTheConnections(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	const version = 20261227120000
	if _, err := p.UpTo(ctx, version-1); err != nil {
		t.Fatal(err)
	}
	insert := func(provider, status string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO connections (id, user_id, provider_id, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
			newID(), newID(), provider, status, at(now), at(now.Add(time.Hour))); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	insert("github", "connected")
	insert("google", "needs_reauth")
	if _, err := p.UpTo(ctx, version); err != nil {
		t.Fatalf("up: %v", err)
	}
	// A replica of the previous version still writes during the deployment.
	insert("spotify", "needs_reauth")
	for provider, want := range map[string]struct{ reason, since string }{
		"github": {"none", "13:00"}, "google": {"revoked", "13:00"}, "spotify": {"none", ""},
	} {
		var reason, since string
		if err := pool.QueryRow(ctx, `SELECT coalesce(status_reason, 'none'), to_char(status_changed_at AT TIME ZONE 'UTC', 'HH24:MI') FROM connections WHERE provider_id = $1`, provider).
			Scan(&reason, &since); err != nil || reason != want.reason || want.since != "" && since != want.since {
			t.Errorf("%s: %q since %q, %v", provider, reason, since, err)
		}
	}
	if _, err := p.DownTo(ctx, version-1); err != nil {
		t.Fatalf("down: %v", err)
	}
}

func TestTheFirstLossOfAConnectionIsKept(t *testing.T) {
	ctx := context.Background()
	_, q := newQueries(t)
	userID := newID()
	connection := connect(t, q, userID, "octocat")
	for i, reason := range []string{"expired", "revoked"} {
		if err := q.MarkNeedsReauth(ctx, db.MarkNeedsReauthParams{ID: connection.ID, Reason: reason, Now: at(now.Add(time.Duration(i+1) * time.Hour))}); err != nil {
			t.Fatal(err)
		}
	}
	lost, err := q.GetConnection(ctx, db.GetConnectionParams{ID: connection.ID, UserID: userID})
	if err != nil || lost.StatusReason.String != "expired" || !lost.StatusChangedAt.Time.Equal(now.Add(time.Hour)) {
		t.Errorf("connection: %+v, %v", lost, err)
	}
}
