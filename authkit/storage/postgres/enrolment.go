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

var _ storage.EnrolmentChallenges = (*Store)(nil)

// CreateEnrolmentChallenge puts a challenge in place of the one of its account.
func (s *Store) CreateEnrolmentChallenge(ctx context.Context, challenge storage.NewEnrolmentChallenge, limits storage.EnrolmentLimits) (string, error) {
	now := challenge.CreatedAt
	locale, err := s.queries.CreateEnrolmentChallenge(ctx, db.CreateEnrolmentChallengeParams{
		UserID:              id(challenge.UserID),
		TokenHash:           challenge.TokenHash,
		CodeHash:            challenge.CodeHash,
		Now:                 timestamp(now),
		ExpiresAt:           timestamp(challenge.ExpiresAt),
		AttemptsWindowStart: timestamp(now.Add(-limits.AttemptWindow)),
		SendsWindowStart:    timestamp(now.Add(-limits.SendWindow)),
		SentBefore:          timestamp(now.Add(-limits.MinDelay)),
		MaxAttempts:         int16(limits.MaxAttempts), //nolint:gosec // a small constant of the library
		MaxSends:            int16(limits.MaxSends),    //nolint:gosec // a small constant of the library
		BackOffice:          challenge.BackOffice,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", s.enrolmentHeld(ctx, challenge.UserID, limits)
	}
	if err != nil {
		return "", fmt.Errorf("create enrolment challenge: %w", err)
	}
	return locale, nil
}

// enrolmentHeld says until when the challenge of an account cannot be replaced.
func (s *Store) enrolmentHeld(ctx context.Context, userID uuid.UUID, limits storage.EnrolmentLimits) error {
	row, err := s.queries.GetEnrolmentLimits(ctx, id(userID))
	if err != nil {
		return fmt.Errorf("read enrolment limits: %w", err)
	}
	retryAt := row.CreatedAt.Time.Add(limits.MinDelay)
	until := func(reached bool, at time.Time) {
		if reached && at.After(retryAt) {
			retryAt = at
		}
	}
	until(int(row.Attempts) >= limits.MaxAttempts, row.AttemptsSince.Time.Add(limits.AttemptWindow))
	until(int(row.Sends) >= limits.MaxSends, row.SendsSince.Time.Add(limits.SendWindow))
	until(row.VerifiedAt.Valid, row.ExpiresAt.Time)
	return storage.EnrolmentHeldError{RetryAt: retryAt.UTC()}
}

// TryEnrolmentCode counts an attempt on the e-mail code of a live challenge.
func (s *Store) TryEnrolmentCode(ctx context.Context, tokenHash, codeHash []byte, now, expiresAt time.Time, maxAttempts int) (storage.EnrolmentChallenge, error) {
	row, err := s.queries.TryEnrolmentCode(ctx, db.TryEnrolmentCodeParams{
		TokenHash:         tokenHash,
		CodeHash:          codeHash,
		Now:               timestamp(now),
		VerifiedExpiresAt: timestamp(expiresAt),
		MaxAttempts:       int16(maxAttempts), //nolint:gosec // a small constant of the library
	})
	return enrolmentChallenge(row.Verified, row.BackOffice, db.User{
		ID: row.ID, Email: row.Email, EmailConfirmedAt: row.EmailConfirmedAt, CreatedAt: row.CreatedAt,
	}, err)
}

// EnrolmentChallenge returns a live challenge.
func (s *Store) EnrolmentChallenge(ctx context.Context, tokenHash []byte, now time.Time) (storage.EnrolmentChallenge, error) {
	row, err := s.queries.GetEnrolmentChallenge(ctx, db.GetEnrolmentChallengeParams{TokenHash: tokenHash, Now: timestamp(now)})
	return enrolmentChallenge(row.Verified, row.BackOffice, db.User{
		ID: row.ID, Email: row.Email, EmailConfirmedAt: row.EmailConfirmedAt, CreatedAt: row.CreatedAt,
	}, err)
}

// EndEnrolment removes a challenge and the sessions of its account.
func (s *Store) EndEnrolment(ctx context.Context, userID uuid.UUID, tokenHash []byte) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		// The account before its rows, as every other change of its factors: two cannot deadlock.
		if err := lockFactors(ctx, q, userID); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return err
		}
		return q.EndEnrolment(ctx, db.EndEnrolmentParams{UserID: id(userID), TokenHash: tokenHash})
	})
	if err != nil {
		return fmt.Errorf("end enrolment: %w", err)
	}
	return nil
}

func enrolmentChallenge(verified, backOffice bool, row db.User, err error) (storage.EnrolmentChallenge, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.EnrolmentChallenge{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.EnrolmentChallenge{}, fmt.Errorf("read enrolment challenge: %w", err)
	}
	return storage.EnrolmentChallenge{User: user(row), Verified: verified, BackOffice: backOffice}, nil
}
