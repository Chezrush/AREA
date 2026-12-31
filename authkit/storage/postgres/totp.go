package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ storage.TOTP = (*Store)(nil)

// TOTPCredential returns the sealed TOTP secret of an account.
func (s *Store) TOTPCredential(ctx context.Context, userID uuid.UUID) (storage.TOTPCredential, error) {
	row, err := s.queries.GetTOTPCredential(ctx, id(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.TOTPCredential{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.TOTPCredential{}, fmt.Errorf("read totp credential: %w", err)
	}
	credential := storage.TOTPCredential{
		UserID:       row.UserID.Bytes,
		SecretSealed: row.SecretSealed,
		KeyID:        row.KeyID,
		CreatedAt:    row.CreatedAt.Time.UTC(),
	}
	if row.ConfirmedAt.Valid {
		credential.ConfirmedAt = row.ConfirmedAt.Time.UTC()
	}
	return credential, nil
}

// SavePendingTOTP stores a secret to confirm.
func (s *Store) SavePendingTOTP(ctx context.Context, pending storage.TOTPCredential) error {
	saved, err := s.queries.SavePendingTOTP(ctx, db.SavePendingTOTPParams{
		UserID:       id(pending.UserID),
		SecretSealed: pending.SecretSealed,
		KeyID:        pending.KeyID,
		Now:          timestamp(pending.CreatedAt),
	})
	if err != nil {
		return fmt.Errorf("save totp credential: %w", err)
	}
	if saved == 0 {
		return storage.ErrTOTPEnabled
	}
	return nil
}

// ConfirmTOTP confirms a pending secret and gives the account its recovery codes, in one
// transaction.
func (s *Store) ConfirmTOTP(ctx context.Context, credential storage.TOTPCredential, step int64, codeHashes [][]byte, now time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, credential.UserID); err != nil {
			return err
		}
		confirmed, err := q.ConfirmTOTP(ctx, db.ConfirmTOTPParams{
			UserID:       id(credential.UserID),
			SecretSealed: credential.SecretSealed,
			Step:         step,
			Now:          timestamp(now),
		})
		if err != nil {
			return err
		}
		if confirmed == 0 {
			return storage.ErrNotFound
		}
		if err := replaceCodes(ctx, q, credential.UserID, codeHashes, now); err != nil {
			return err
		}
		return s.reportFactor(ctx, tx, events.Event{Kind: events.FactorEnabled, UserID: credential.UserID, OccurredAt: now})
	})
	if err != nil {
		return fmt.Errorf("confirm totp: %w", err)
	}
	return nil
}

// UseTOTPStep records a time step that is later than the last one.
func (s *Store) UseTOTPStep(ctx context.Context, userID uuid.UUID, step int64) error {
	used, err := s.queries.UseTOTPStep(ctx, db.UseTOTPStepParams{UserID: id(userID), Step: step})
	if err != nil {
		return fmt.Errorf("use totp step: %w", err)
	}
	if used == 0 {
		return storage.ErrNotFound
	}
	return nil
}

// ReopenTOTP exchanges a recovery code for a pending secret, in one transaction.
func (s *Store) ReopenTOTP(ctx context.Context, pending storage.TOTPCredential, codeHash []byte, now time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, pending.UserID); err != nil {
			return err
		}
		if err := useCode(ctx, q, pending.UserID, codeHash, now); err != nil {
			return err
		}
		// The former sessions end with the former factor, and a verified enrollment challenge, which
		// would hold back the next code, goes with them.
		if _, err := q.DeleteUserSessions(ctx, id(pending.UserID)); err != nil {
			return err
		}
		if err := q.DeleteEnrolmentChallengeOfUser(ctx, id(pending.UserID)); err != nil {
			return err
		}
		return q.ReplaceTOTP(ctx, db.ReplaceTOTPParams{
			UserID:       id(pending.UserID),
			SecretSealed: pending.SecretSealed,
			KeyID:        pending.KeyID,
			Now:          timestamp(pending.CreatedAt),
		})
	})
	if err != nil {
		return fmt.Errorf("reopen totp: %w", err)
	}
	return nil
}

// DeleteTOTP removes the confirmed secret of an account, and its recovery codes when no passkey is
// left, in one transaction.
func (s *Store) DeleteTOTP(ctx context.Context, userID uuid.UUID, now time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, userID); err != nil {
			return err
		}
		deleted, err := q.DeleteConfirmedTOTP(ctx, id(userID))
		if err != nil {
			return err
		}
		if deleted == 0 {
			return storage.ErrNotFound
		}
		if err := q.DeleteOrphanRecoveryCodes(ctx, id(userID)); err != nil {
			return err
		}
		remains, err := q.HasSecondFactor(ctx, id(userID))
		if err != nil {
			return err
		}
		return s.reportFactor(ctx, tx, events.Event{Kind: events.FactorDisabled, UserID: userID, FactorRemains: remains.Bool, OccurredAt: now})
	})
	if err != nil {
		return fmt.Errorf("delete totp: %w", err)
	}
	return nil
}

// reportFactor writes the event of a change of the second factor in its transaction.
func (s *Store) reportFactor(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if s.outbox == nil {
		return nil
	}
	// One account changes once at a given time: a later change of the same kind is another event.
	e.Key = e.UserID.String() + "/" + e.OccurredAt.UTC().Format(time.RFC3339Nano)
	return s.outbox.Emit(ctx, tx, e)
}
