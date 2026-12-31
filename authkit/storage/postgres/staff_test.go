package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"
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
		return store.GrantRole(ctx, storage.StaffRole{UserID: user, Role: role, GrantedBy: by, GrantedAt: now})
	}
	holds := func(user uuid.UUID, want ...principal.Role) {
		t.Helper()
		got, err := store.Roles(ctx, user)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("Roles() = %v, %v, want %v", got, err, want)
		}
	}

	holds(ada)
	if err := store.TransferOwner(ctx, ada, now); !errors.Is(err, storage.ErrNotFound) {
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
	if err := store.TransferOwner(ctx, bob, now); err != nil {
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
	if err := store.TransferOwner(ctx, bob, now); err == nil || errors.Is(err, storage.ErrNotFound) {
		t.Errorf("TransferOwner() on a closed pool: %v", err)
	}
}
