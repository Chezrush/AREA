package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ storage.RecoveryCodes = (*Store)(nil)

// ReplaceRecoveryCodes gives an account with a second factor a new set of codes.
func (s *Store) ReplaceRecoveryCodes(ctx context.Context, userID uuid.UUID, codeHashes [][]byte, now time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, userID); err != nil {
			return err
		}
		enabled, err := q.HasSecondFactor(ctx, id(userID))
		if err != nil {
			return err
		}
		if !enabled.Bool {
			return storage.ErrNotFound
		}
		return replaceCodes(ctx, q, userID, codeHashes, now)
	})
	if err != nil {
		return fmt.Errorf("replace recovery codes: %w", err)
	}
	return nil
}

// CountRecoveryCodes counts the unused codes of an account.
func (s *Store) CountRecoveryCodes(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := s.queries.CountRecoveryCodes(ctx, id(userID))
	if err != nil {
		return 0, fmt.Errorf("count recovery codes: %w", err)
	}
	return int(count), nil
}

// UseRecoveryCode marks a code as used and gives then the same transaction to open the session
// in: both are committed together.
func (s *Store) UseRecoveryCode(ctx context.Context, userID uuid.UUID, codeHash []byte, now time.Time, then func(context.Context, storage.SessionCreator) error) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		// Before the code: then updates the account to open the session.
		if err := lockFactors(ctx, q, userID); err != nil {
			return err
		}
		if err := useCode(ctx, q, userID, codeHash, now); err != nil {
			return err
		}
		// Without a pool: only what goes through the queries of the transaction can be called.
		return then(ctx, &Store{queries: q})
	})
	if err != nil {
		return fmt.Errorf("use recovery code: %w", err)
	}
	return nil
}

func replaceCodes(ctx context.Context, q *db.Queries, userID uuid.UUID, codeHashes [][]byte, now time.Time) error {
	if err := q.DeleteRecoveryCodes(ctx, id(userID)); err != nil {
		return err
	}
	for _, hash := range codeHashes {
		err := q.CreateRecoveryCode(ctx, db.CreateRecoveryCodeParams{
			ID:       id(uuid.NewV7()),
			UserID:   id(userID),
			CodeHash: hash,
			Now:      timestamp(now),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func useCode(ctx context.Context, q *db.Queries, userID uuid.UUID, codeHash []byte, now time.Time) error {
	used, err := q.UseRecoveryCode(ctx, db.UseRecoveryCodeParams{UserID: id(userID), CodeHash: codeHash, Now: timestamp(now)})
	if err != nil {
		return err
	}
	if used == 0 {
		return storage.ErrNotFound
	}
	return nil
}

// lockFactors holds the second factors of an account until the transaction ends. It returns
// ErrNotFound when the account is gone.
func lockFactors(ctx context.Context, q *db.Queries, userID uuid.UUID) error {
	_, err := q.LockFactors(ctx, id(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.ErrNotFound
	}
	return err
}
