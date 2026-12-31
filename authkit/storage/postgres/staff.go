package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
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
func (s *Store) GrantRole(ctx context.Context, grant storage.StaffRole) (storage.Dropped, error) {
	grantedBy := id(grant.GrantedBy)
	grantedBy.Valid = grant.GrantedBy != uuid.Nil()
	dropped, err := s.giveRole(ctx, grant.UserID, func(q *db.Queries) (bool, error) {
		added, err := q.GrantStaffRole(ctx, db.GrantStaffRoleParams{
			UserID:    id(grant.UserID),
			Role:      string(grant.Role),
			GrantedBy: grantedBy,
			Now:       timestamp(grant.GrantedAt),
		})
		return added > 0, err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == ownerIndex {
		return storage.Dropped{}, storage.ErrOwnerExists
	}
	if err != nil {
		return storage.Dropped{}, fmt.Errorf("grant staff role: %w", err)
	}
	return dropped, nil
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
func (s *Store) TransferOwner(ctx context.Context, userID uuid.UUID, now time.Time) (storage.Dropped, error) {
	dropped, err := s.giveRole(ctx, userID, func(q *db.Queries) (bool, error) {
		held, err := q.ListStaffRoles(ctx, id(userID))
		if err != nil || slices.Contains(held, string(principal.Owner)) {
			return false, err // already the owner: nothing changes, nothing ends
		}
		changed, err := q.TransferOwner(ctx, db.TransferOwnerParams{UserID: id(userID), Now: timestamp(now)})
		if err == nil && changed == 0 {
			err = storage.ErrNotFound
		}
		return true, err
	})
	if err != nil {
		return storage.Dropped{}, fmt.Errorf("transfer the owner role: %w", err)
	}
	return dropped, nil
}

// giveRole runs give and removes what a new role does not trust, in one transaction. The lock on
// the account keeps a new session or factor from slipping in between.
func (s *Store) giveRole(ctx context.Context, userID uuid.UUID, give func(*db.Queries) (added bool, err error)) (storage.Dropped, error) {
	var dropped storage.Dropped
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		// An unknown account is refused by give, with the constraint that it breaks.
		if err := lockFactors(ctx, q, userID); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return err
		}
		held, err := q.ListStaffRoles(ctx, id(userID))
		if err != nil {
			return err
		}
		added, err := give(q)
		if err != nil || !added {
			return err
		}
		sessions, err := q.DeleteUserSessions(ctx, id(userID))
		if err != nil {
			return err
		}
		dropped.Sessions = int(sessions)
		if len(held) > 0 {
			return nil
		}
		return dropFactors(ctx, q, userID, &dropped)
	})
	if err != nil {
		return storage.Dropped{}, fmt.Errorf("change the roles of an account: %w", err)
	}
	return dropped, nil
}

func dropFactors(ctx context.Context, q *db.Queries, userID uuid.UUID, dropped *storage.Dropped) error {
	codes, err := q.CountRecoveryCodes(ctx, id(userID))
	if err != nil {
		return err
	}
	if err := q.DeleteRecoveryCodes(ctx, id(userID)); err != nil {
		return err
	}
	apps, err := q.DeleteTOTP(ctx, id(userID))
	if err != nil {
		return err
	}
	passkeys, err := q.DeletePasskeysOfUser(ctx, id(userID))
	if err != nil {
		return err
	}
	dropped.RecoveryCodes, dropped.TOTP, dropped.Passkeys = int(codes), apps > 0, int(passkeys)
	return q.DeletePendingSignIns(ctx, id(userID))
}
