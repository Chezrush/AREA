package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ storage.PasskeyAssertions = (*Store)(nil)

// UsePasskey records an assertion whose counter went up.
func (s *Store) UsePasskey(ctx context.Context, passkeyID uuid.UUID, signCount uint32, backupState bool, now time.Time) error {
	used, err := s.queries.UsePasskey(ctx, db.UsePasskeyParams{
		ID: id(passkeyID), SignCount: int64(signCount), BackupState: backupState, Now: timestamp(now),
	})
	if err != nil {
		return fmt.Errorf("use passkey: %w", err)
	}
	if used > 0 {
		return nil
	}
	exists, err := s.queries.PasskeyExists(ctx, id(passkeyID))
	if err != nil {
		return fmt.Errorf("use passkey: %w", err)
	}
	if !exists {
		return storage.ErrNotFound
	}
	return storage.ErrStaleCounter
}
