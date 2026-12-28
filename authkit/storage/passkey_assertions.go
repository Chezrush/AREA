package storage

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// ErrStaleCounter refuses an assertion whose signature counter did not go up.
var ErrStaleCounter = errors.New("the signature counter did not go up")

// PasskeyAssertions records the uses of the passkeys.
type PasskeyAssertions interface { //nolint:iface // the port that the adapters implement and the services consume
	// UsePasskey records an assertion. It records nothing and returns ErrStaleCounter when
	// signCount did not go up from a counter other than 0, ErrNotFound when the passkey is gone.
	UsePasskey(ctx context.Context, passkeyID uuid.UUID, signCount uint32, backupState bool, now time.Time) error
}
