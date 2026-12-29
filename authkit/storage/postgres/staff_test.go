package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

func TestStaffRoles(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	store := postgres.New(pool)
	ada := uuid.UUID(createUser(t, q, "ada@example.org").ID.Bytes)
	bob := uuid.UUID(createUser(t, q, "bob@example.org").ID.Bytes)
	grant := func(user uuid.UUID, role principal.Role, by uuid.UUID) error {
		_, err := store.GrantRole(ctx, storage.StaffRole{UserID: user, Role: role, GrantedBy: by, GrantedAt: now})
		return err
	}
	holds := func(user uuid.UUID, want ...principal.Role) {
		t.Helper()
		got, err := store.Roles(ctx, user)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("Roles() = %v, %v, want %v", got, err, want)
		}
	}

	holds(ada)
	if _, err := store.TransferOwner(ctx, ada, now); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("transfer without an owner: %v, want ErrNotFound", err)
	}
	for _, role := range principal.Roles() {
		if err := grant(ada, role, uuid.Nil()); err != nil {
			t.Fatalf("grant %s: %v", role, err)
		}
		if err := grant(ada, role, uuid.Nil()); err != nil {
			t.Fatalf("grant %s again: %v", role, err)
		}
	}
	if err := grant(bob, principal.Owner, uuid.Nil()); !errors.Is(err, storage.ErrOwnerExists) {
		t.Fatalf("second owner: %v, want ErrOwnerExists", err)
	}
	holds(bob)
	if err := grant(bob, "root", uuid.Nil()); pgCode(err) != "23514" {
		t.Fatalf("unknown role: %v, want 23514 (check_violation)", err)
	}
	if err := grant(uuid.NewV7(), principal.Support, uuid.Nil()); pgCode(err) != "23503" {
		t.Fatalf("unknown account: %v, want 23503 (foreign_key_violation)", err)
	}

	if err := grant(bob, principal.Support, ada); err != nil {
		t.Fatal(err)
	}
	if _, err := store.TransferOwner(ctx, bob, now); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	holds(bob, principal.Owner, principal.Support)
	holds(ada, principal.Admin, principal.Dev, principal.Ops, principal.Privacy, principal.Product, principal.ReadOnly, principal.Support)

	if err := store.RemoveRole(ctx, ada, principal.Dev); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveRole(ctx, ada, principal.Dev); err != nil {
		t.Fatalf("remove again: %v", err)
	}
	holds(ada, principal.Admin, principal.Ops, principal.Privacy, principal.Product, principal.ReadOnly, principal.Support)

	// Deleting an account removes its roles, and keeps those it granted.
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", ada.String()); err != nil {
		t.Fatal(err)
	}
	holds(ada)
	holds(bob, principal.Owner, principal.Support)

	pool.Close()
	if _, err := store.Roles(ctx, bob); err == nil {
		t.Error("Roles() on a closed pool succeeded")
	}
	if err := grant(bob, principal.Ops, uuid.Nil()); err == nil || errors.Is(err, storage.ErrOwnerExists) {
		t.Errorf("GrantRole() on a closed pool: %v", err)
	}
	if err := store.RemoveRole(ctx, bob, principal.Ops); err == nil {
		t.Error("RemoveRole() on a closed pool succeeded")
	}
	if _, err := store.TransferOwner(ctx, bob, now); err == nil || errors.Is(err, storage.ErrNotFound) {
		t.Errorf("TransferOwner() on a closed pool: %v", err)
	}
}

// What was registered before the first role, with the password alone, is not trusted.
func TestAFirstRoleRemovesTheFormerFactors(t *testing.T) {
	ctx := context.Background()
	pool, _ := newStore(t)
	store := postgres.New(pool)
	ada := uuid.New()
	for _, insert := range []string{
		"INSERT INTO users (id, email, password_hash) VALUES ($1, 'ada@example.org', 'hash')",
		"INSERT INTO totp_credentials (user_id, secret_sealed, key_id, confirmed_at) VALUES ($1, 's', 'k', now())",
		"INSERT INTO recovery_codes (id, user_id, code_hash) VALUES (gen_random_uuid(), $1, 'h')",
		`INSERT INTO webauthn_credentials (id, user_id, rp_id, credential_id, public_key, sign_count, transports, aaguid,
			attestation_type, backup_eligible, backup_state, name)
			VALUES (gen_random_uuid(), $1, 'localhost', 'c', 'k', 0, '{}', gen_random_uuid(), 'none', false, false, 'key')`,
		"INSERT INTO sessions (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, sha256('t'), now())",
		"INSERT INTO login_challenges (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, sha256('l'), now())",
	} {
		if _, err := pool.Exec(ctx, insert, ada.String()); err != nil {
			t.Fatal(err)
		}
	}
	grant := func(role principal.Role) storage.Dropped {
		t.Helper()
		dropped, err := store.GrantRole(ctx, storage.StaffRole{UserID: ada, Role: role, GrantedAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		return dropped
	}

	if got := grant(principal.Support); got != (storage.Dropped{TOTP: true, RecoveryCodes: 1, Passkeys: 1, Sessions: 1}) {
		t.Fatalf("dropped = %+v", got)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM totp_credentials) + (SELECT count(*) FROM recovery_codes) +
		(SELECT count(*) FROM webauthn_credentials) + (SELECT count(*) FROM sessions) + (SELECT count(*) FROM login_challenges)`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d rows left, %v", left, err)
	}

	// A further role ends the sessions and keeps the factors; a role already held changes nothing.
	for _, insert := range []string{
		"INSERT INTO totp_credentials (user_id, secret_sealed, key_id, confirmed_at) VALUES ($1, 's', 'k', now())",
		"INSERT INTO sessions (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, sha256('t'), now())",
	} {
		if _, err := pool.Exec(ctx, insert, ada.String()); err != nil {
			t.Fatal(err)
		}
	}
	if got := grant(principal.Support); got != (storage.Dropped{}) {
		t.Fatalf("dropped = %+v", got)
	}
	if got := grant(principal.Ops); got != (storage.Dropped{Sessions: 1}) {
		t.Fatalf("dropped = %+v", got)
	}
}

func TestTransferringTheOwnerToItselfEndsNothing(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	store := postgres.New(pool)
	ada := uuid.UUID(createUser(t, q, "ada@example.org").ID.Bytes)
	if _, err := store.GrantRole(ctx, storage.StaffRole{UserID: ada, Role: principal.Owner, GrantedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO sessions (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, sha256('t'), now())", ada.String()); err != nil {
		t.Fatal(err)
	}
	dropped, err := store.TransferOwner(ctx, ada, now.Add(time.Hour))
	if err != nil || dropped != (storage.Dropped{}) {
		t.Fatalf("TransferOwner() = %+v, %v", dropped, err)
	}
	var sessions int
	var granted time.Time
	err = pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM sessions), granted_at FROM staff_roles").Scan(&sessions, &granted)
	if err != nil || sessions != 1 || !granted.Equal(now) {
		t.Fatalf("%d sessions, granted at %v, %v", sessions, granted, err)
	}
}

// EndEnrolment locks the account first: it waits for a change of the roles instead of crossing it.
func TestEndingAnEnrollmentWaitsForTheAccount(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	store := postgres.New(pool)
	ada := uuid.UUID(createUser(t, q, "ada@example.org").ID.Bytes)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE", ada.String()); err != nil {
		t.Fatal(err)
	}
	blocked, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if err := store.EndEnrolment(blocked, ada, []byte("none")); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("EndEnrolment() on a locked account = %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for _, account := range []uuid.UUID{ada, uuid.New()} {
		if err := store.EndEnrolment(ctx, account, []byte("none")); err != nil {
			t.Fatalf("EndEnrolment() = %v", err)
		}
	}
}
