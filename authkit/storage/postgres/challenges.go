package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ storage.LoginChallenges = (*Store)(nil)

// CreateLoginChallenge stores a challenge and drops the expired ones of its account.
func (s *Store) CreateLoginChallenge(ctx context.Context, challenge storage.NewLoginChallenge) error {
	err := s.queries.CreateLoginChallenge(ctx, db.CreateLoginChallengeParams{
		ID:         id(challenge.ID),
		UserID:     id(challenge.UserID),
		TokenHash:  challenge.TokenHash,
		ExpiresAt:  timestamp(challenge.ExpiresAt),
		Now:        timestamp(challenge.CreatedAt),
		BackOffice: challenge.BackOffice,
	})
	if err != nil {
		return fmt.Errorf("create login challenge: %w", err)
	}
	return nil
}

// TryLoginChallenge counts an attempt on a live challenge.
func (s *Store) TryLoginChallenge(ctx context.Context, tokenHash []byte, now time.Time, maxAttempts int) (storage.LoginChallenge, error) {
	row, err := s.queries.TryLoginChallenge(ctx, db.TryLoginChallengeParams{
		TokenHash:   tokenHash,
		Now:         timestamp(now),
		MaxAttempts: int16(maxAttempts), //nolint:gosec // a small constant of the library
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.LoginChallenge{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.LoginChallenge{}, fmt.Errorf("try login challenge: %w", err)
	}
	return storage.LoginChallenge{
		ID:         row.ID.Bytes,
		BackOffice: row.BackOffice,
		User: user(db.User{
			ID:               row.UserID,
			Email:            row.Email,
			EmailConfirmedAt: row.EmailConfirmedAt,
			CreatedAt:        row.CreatedAt,
		}),
	}, nil
}

// LoginChallenge reads a live challenge.
func (s *Store) LoginChallenge(ctx context.Context, tokenHash []byte, now time.Time, maxAttempts int) (storage.LoginChallenge, error) {
	row, err := s.queries.GetLoginChallenge(ctx, db.GetLoginChallengeParams{
		TokenHash:   tokenHash,
		Now:         timestamp(now),
		MaxAttempts: int16(maxAttempts), //nolint:gosec // a small constant of the library
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.LoginChallenge{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.LoginChallenge{}, fmt.Errorf("read login challenge: %w", err)
	}
	return storage.LoginChallenge{
		ID:         row.ID.Bytes,
		BackOffice: row.BackOffice,
		User: user(db.User{
			ID:               row.UserID,
			Email:            row.Email,
			EmailConfirmedAt: row.EmailConfirmedAt,
			CreatedAt:        row.CreatedAt,
		}),
	}, nil
}
