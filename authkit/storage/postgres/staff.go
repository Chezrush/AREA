package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

const ownerIndex = "uq_staff_roles_owner"

var _ storage.StaffRoles = (*Store)(nil)

// Roles returns the platform roles of an account.
func (s *Store) Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error) {
	rows, err := s.queries.ListStaffRoles(ctx, id(userID))
	if err != nil {
		return nil, fmt.Errorf("read staff roles: %w", err)
	}
	roles := make([]principal.Role, len(rows))
	for i, role := range rows {
		roles[i] = principal.Role(role)
	}
	return roles, nil
}

// GrantRole gives a platform role to an account.
func (s *Store) GrantRole(ctx context.Context, grant storage.StaffRole) error {
	grantedBy := id(grant.GrantedBy)
	grantedBy.Valid = grant.GrantedBy != uuid.Nil()
	err := s.queries.GrantStaffRole(ctx, db.GrantStaffRoleParams{
		UserID:    id(grant.UserID),
		Role:      string(grant.Role),
		GrantedBy: grantedBy,
		Now:       timestamp(grant.GrantedAt),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == ownerIndex {
		return storage.ErrOwnerExists
	}
	if err != nil {
		return fmt.Errorf("grant staff role: %w", err)
	}
	return nil
}

// RemoveRole takes a platform role away from an account.
func (s *Store) RemoveRole(ctx context.Context, userID uuid.UUID, role principal.Role) error {
	if err := s.queries.RemoveStaffRole(ctx, db.RemoveStaffRoleParams{UserID: id(userID), Role: string(role)}); err != nil {
		return fmt.Errorf("remove staff role: %w", err)
	}
	return nil
}

// TransferOwner moves the owner role to another account in one statement, so there is never a
// moment with two owners or none.
func (s *Store) TransferOwner(ctx context.Context, userID uuid.UUID, now time.Time) error {
	changed, err := s.queries.TransferOwner(ctx, db.TransferOwnerParams{UserID: id(userID), Now: timestamp(now)})
	if err != nil {
		return fmt.Errorf("transfer the owner role: %w", err)
	}
	if changed == 0 {
		return storage.ErrNotFound
	}
	return nil
}
