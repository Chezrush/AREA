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

// AuthenticatedAt returns when the user of a session last proved who they are.
func (s *Store) AuthenticatedAt(ctx context.Context, tokenHash []byte) (time.Time, error) {
	at, err := s.queries.GetSessionAuthenticatedAt(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, storage.ErrNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read authentication time: %w", err)
	}
	return at.Time.UTC(), nil
}

// Reauthenticate records a new proof on a session that is still there.
func (s *Store) Reauthenticate(ctx context.Context, tokenHash []byte, now time.Time) error {
	changed, err := s.queries.ReauthenticateSession(ctx, db.ReauthenticateSessionParams{TokenHash: tokenHash, Now: timestamp(now)})
	if err != nil {
		return fmt.Errorf("reauthenticate session: %w", err)
	}
	if changed == 0 {
		return storage.ErrNotFound
	}
	return nil
}
