package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ storage.PasswordResets = (*Store)(nil)

// SavePasswordReset replaces the password reset of an account. It returns storage.ErrNotFound for
// an account that may not reset its password.
func (s *Store) SavePasswordReset(ctx context.Context, reset storage.NewPasswordReset) error {
	saved, err := s.queries.SavePasswordReset(ctx, db.SavePasswordResetParams{
		ID:        id(reset.ID),
		UserID:    id(reset.UserID),
		TokenHash: reset.TokenHash,
		ExpiresAt: timestamp(reset.ExpiresAt),
		Now:       timestamp(reset.CreatedAt),
	})
	if err != nil {
		return fmt.Errorf("save password reset: %w", err)
	}
	if saved == 0 {
		return storage.ErrNotFound
	}
	return nil
}

// PasswordResetUser returns the account that a live token may give a new password.
func (s *Store) PasswordResetUser(ctx context.Context, tokenHash []byte, now time.Time) (storage.User, error) {
	row, err := s.queries.GetPasswordResetUser(ctx, db.GetPasswordResetUserParams{TokenHash: tokenHash, Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.User{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.User{}, fmt.Errorf("read password reset: %w", err)
	}
	return user(db.User{ID: row.ID, Email: row.Email, EmailConfirmedAt: row.EmailConfirmedAt, CreatedAt: row.CreatedAt}), nil
}

// ResetPassword uses up a live token, in one transaction with the new password, the closing of what
// is open and, with an outbox, the event that warns the user.
func (s *Store) ResetPassword(ctx context.Context, tokenHash []byte, passwordHash string, now time.Time) (storage.User, error) {
	var changed db.User
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		// The account is locked first: see the query.
		userID, err := q.LockPasswordResetUser(ctx, tokenHash)
		if err != nil {
			return err
		}
		resetID, err := q.UsePasswordReset(ctx, db.UsePasswordResetParams{TokenHash: tokenHash, UserID: userID, Now: timestamp(now)})
		if err != nil {
			return err
		}
		changed, err = q.SetPassword(ctx, db.SetPasswordParams{ID: userID, PasswordHash: passwordHash, Now: timestamp(now)})
		if err != nil {
			return err
		}
		if _, err := q.DeleteUserSessions(ctx, userID); err != nil {
			return err
		}
		for _, closeAll := range []func(context.Context, pgtype.UUID) error{
			q.DeleteUserLoginChallenges, q.DeleteUserWebAuthnCeremonies, q.DeletePendingTOTP,
			q.DeleteEnrolmentChallengeOfUser,
		} {
			if err := closeAll(ctx, userID); err != nil {
				return err
			}
		}
		if s.outbox == nil {
			return nil
		}
		return s.outbox.Emit(ctx, tx, events.Event{
			Kind: events.PasswordChanged, UserID: userID.Bytes, Key: uuid.UUID(resetID.Bytes).String(), OccurredAt: now,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.User{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.User{}, fmt.Errorf("reset password: %w", err)
	}
	return user(changed), nil
}
