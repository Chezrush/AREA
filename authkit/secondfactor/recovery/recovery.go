// Package recovery holds the single-use codes that stand in for a lost second factor (ADR 0027).
// A code is 80 random bits shown as four groups of four base32 characters. Only its SHA-256 digest
// is stored, and it is shown only when it is made.
package recovery

import (
	"context"
	"encoding/base32"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
)

const (
	// Count is the number of codes of a set.
	Count = 10
	// codeBytes is 80 bits: too many to guess, so a plain digest is enough to store a code.
	codeBytes  = 10
	codeLength = 16 // codeBytes in base32
	groupSize  = 4
)

// Errors of the use cases.
var (
	// ErrInvalidCode refuses a code that is malformed, unknown, replaced or already used.
	ErrInvalidCode = errors.New("recovery: the code is not valid")
	// ErrNotEnabled means that the account has no second factor, so no recovery codes.
	ErrNotEnabled = errors.New("recovery: there is no second factor")
	// ErrStaff refuses to open a session with a code for a member of the staff: their code only
	// reopens a TOTP enrolment (totp.Authenticator.Reopen).
	ErrStaff = errors.New("recovery: a staff code only reopens a TOTP enrolment")
)

// Secrets gives randomness and hashing: authkit does no cryptography itself.
type Secrets interface {
	// RandomBytes returns n bytes from a cryptographic source.
	RandomBytes(n int) []byte
	// HashToken returns the SHA-256 digest of value.
	HashToken(value string) []byte
}

// Store is what the codes use.
type Store interface {
	storage.RecoveryCodes
	// Roles returns the platform roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Generate returns a new set of codes, for the user, and their digests, for the store.
func Generate(secrets Secrets) (codes []string, hashes [][]byte) {
	codes, hashes = make([]string, Count), make([][]byte, Count)
	for i := range codes {
		plain := base32.StdEncoding.EncodeToString(secrets.RandomBytes(codeBytes))
		groups := make([]string, 0, codeLength/groupSize)
		for start := 0; start < codeLength; start += groupSize {
			groups = append(groups, plain[start:start+groupSize])
		}
		codes[i], hashes[i] = strings.Join(groups, "-"), secrets.HashToken(plain)
	}
	return codes, hashes
}

// Hash returns the digest of a code as a user typed it: case, spaces and dashes do not count. It
// returns ErrInvalidCode for a value that cannot be a code.
func Hash(secrets Secrets, typed string) ([]byte, error) {
	plain := strings.ToUpper(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Pd, r) {
			return -1
		}
		return r
	}, typed))
	if len(plain) != codeLength {
		return nil, ErrInvalidCode
	}
	if _, err := base32.StdEncoding.DecodeString(plain); err != nil {
		return nil, ErrInvalidCode
	}
	return secrets.HashToken(plain), nil
}

// Codes runs the use cases.
type Codes struct {
	store   Store
	secrets Secrets
	clock   Clock
	logger  *slog.Logger
}

// New returns the use cases.
func New(store Store, secrets Secrets, clock Clock, logger *slog.Logger) *Codes {
	return &Codes{store: store, secrets: secrets, clock: clock, logger: logger}
}

// Regenerate replaces the codes of an account with a new set, returned this once. The caller has
// re-authenticated the user.
func (c *Codes) Regenerate(ctx context.Context, userID uuid.UUID) ([]string, error) {
	codes, hashes := Generate(c.secrets)
	err := c.store.ReplaceRecoveryCodes(ctx, userID, hashes, c.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotEnabled
	}
	if err != nil {
		return nil, fmt.Errorf("regenerate recovery codes: %w", err)
	}
	c.logger.InfoContext(ctx, "recovery_codes.regenerated", slog.String("user_id", userID.String()))
	return codes, nil
}

// Remaining returns how many codes of an account are left.
func (c *Codes) Remaining(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := c.store.CountRecoveryCodes(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count recovery codes: %w", err)
	}
	return count, nil
}

// Usable says whether a code of the account can be the second step of a sign-in: some are left and
// the account is not one of the staff.
func (c *Codes) Usable(ctx context.Context, userID uuid.UUID) (bool, error) {
	roles, err := c.store.Roles(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("usable recovery codes: %w", err)
	}
	if (principal.Principal{UserID: userID, Roles: roles}).Staff() {
		return false, nil
	}
	left, err := c.Remaining(ctx, userID)
	return left > 0, err
}

// Use takes a code as the second step of a sign-in. open opens the session in the transaction
// that uses up the code, with session.Sessions.In(tx): both are kept, or neither, and the token
// is given to the client only when Use returns nil. open uses no other connection, and is not
// called for a code that is not valid. Use returns ErrStaff, and leaves the code unused, for a
// member of the staff. The caller limits the attempts.
func (c *Codes) Use(ctx context.Context, userID uuid.UUID, code string, open func(ctx context.Context, tx storage.SessionCreator) error) error {
	hash, err := Hash(c.secrets, code)
	if err != nil {
		return err
	}
	roles, err := c.store.Roles(ctx, userID)
	if err != nil {
		return fmt.Errorf("use recovery code: %w", err)
	}
	if (principal.Principal{UserID: userID, Roles: roles}).Staff() {
		return ErrStaff
	}
	err = c.store.UseRecoveryCode(ctx, userID, hash, c.clock.Now(), open)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrInvalidCode
	}
	if err != nil {
		return fmt.Errorf("use recovery code: %w", err)
	}
	c.logger.InfoContext(ctx, "recovery_codes.used", slog.String("user_id", userID.String()))
	return nil
}
