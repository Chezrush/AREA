// Package totp is the second factor of an authenticator application (RFC 6238, ADR 0027). The
// secret is sealed by the server before it is stored, and a time step is accepted once.
//
// pquerna/otp computes and compares the codes, with the HMAC of the standard library. The secret
// comes from the injected randomness: the library is never left to draw it.
package totp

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

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/storage"
)

// The parameters that authenticator applications expect.
const (
	period      = 30 * time.Second
	skew        = 1  // steps accepted before and after the current one, for clocks that differ
	secretBytes = 20 // the size of a SHA-1 digest (RFC 4226 § 4)
	digits      = otp.DigitsSix
	algorithm   = otp.AlgorithmSHA1
)

var base32NoPadding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Errors of the use cases.
var (
	// ErrAlreadyEnabled refuses to enroll an account that has a confirmed secret.
	ErrAlreadyEnabled = errors.New("totp: already enabled")
	// ErrNotEnrolled means that there is no pending enrolment to confirm.
	ErrNotEnrolled = errors.New("totp: there is no pending enrolment")
	// ErrNotEnabled means that the account has no confirmed secret.
	ErrNotEnabled = errors.New("totp: not enabled")
	// ErrInvalidCode refuses a code that is wrong, too old or already used.
	ErrInvalidCode = errors.New("totp: the code is not valid")
	// ErrNotStaff refuses to reopen an enrollment for a user of the product, whose recovery code
	// is a second step (recovery.Codes.Use).
	ErrNotStaff = errors.New("totp: only a staff member reopens an enrollment with a code")
	// ErrStaffFactor refuses to leave a member of the staff without their second factor.
	ErrStaffFactor = errors.New("totp: a staff member keeps a second factor")
)

// Cipher encrypts the secrets at rest. aad is not stored: it binds a sealed value to its place.
type Cipher interface {
	Seal(plaintext, aad []byte) []byte
	// Open fails on another key, another aad or altered bytes.
	Open(sealed, aad []byte) ([]byte, error)
	// KeyID names the key without revealing it.
	KeyID() string
}

// Store is what TOTP uses.
type Store interface {
	storage.TOTP
	// Roles returns the platform roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Authenticator runs the use cases.
type Authenticator struct {
	store   Store
	cipher  Cipher
	secrets recovery.Secrets
	clock   Clock
	issuer  string
	logger  *slog.Logger
}

// New returns the use cases. issuer is the name that an authenticator application shows.
func New(store Store, cipher Cipher, secrets recovery.Secrets, clock Clock, issuer string, logger *slog.Logger) *Authenticator {
	return &Authenticator{store: store, cipher: cipher, secrets: secrets, clock: clock, issuer: issuer, logger: logger}
}

// Enrolment is what an authenticator application needs. It is given once, when it starts.
type Enrolment struct {
	URI    string // otpauth://, often shown as a QR code
	Secret string // the same secret in base32, to type by hand
}

// Status says whether an account has TOTP enabled.
type Status struct {
	Enabled bool
	Since   time.Time // zero when not enabled
}

// Status returns the state of TOTP for an account. A pending enrolment is not enabled.
func (a *Authenticator) Status(ctx context.Context, userID uuid.UUID) (Status, error) {
	credential, err := a.store.TOTPCredential(ctx, userID)
	if errors.Is(err, storage.ErrNotFound) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, fmt.Errorf("totp status: %w", err)
	}
	return Status{Enabled: !credential.ConfirmedAt.IsZero(), Since: credential.ConfirmedAt}, nil
}

// Start begins an enrolment with a new secret, in place of a pending one. The caller has
// re-authenticated the user. accountName tells the entry apart in the application.
func (a *Authenticator) Start(ctx context.Context, userID uuid.UUID, accountName string) (Enrolment, error) {
	enrolment, pending, err := a.pending(userID, accountName)
	if err != nil {
		return Enrolment{}, err
	}
	err = a.store.SavePendingTOTP(ctx, pending)
	if errors.Is(err, storage.ErrTOTPEnabled) {
		return Enrolment{}, ErrAlreadyEnabled
	}
	if err != nil {
		return Enrolment{}, fmt.Errorf("start totp enrolment: %w", err)
	}
	return enrolment, nil
}

// Reopen uses up a recovery code and starts a new enrolment in place of the current secret,
// which stops working at once. It is all that a recovery code of a staff member does: the caller
// then lets them confirm, and nothing else. It returns ErrNotStaff for a user of the product and
// recovery.ErrInvalidCode for a code that cannot be used; neither uses up a code. The caller has
// checked the password and limits the attempts.
func (a *Authenticator) Reopen(ctx context.Context, userID uuid.UUID, accountName, code string) (Enrolment, error) {
	hash, err := recovery.Hash(a.secrets, code)
	if err != nil {
		return Enrolment{}, err
	}
	roles, err := a.store.Roles(ctx, userID)
	if err != nil {
		return Enrolment{}, fmt.Errorf("reopen totp enrolment: %w", err)
	}
	if !(principal.Principal{UserID: userID, Roles: roles}).Staff() {
		return Enrolment{}, ErrNotStaff
	}
	enrolment, pending, err := a.pending(userID, accountName)
	if err != nil {
		return Enrolment{}, err
	}
	err = a.store.ReopenTOTP(ctx, pending, hash, a.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return Enrolment{}, recovery.ErrInvalidCode
	}
	if err != nil {
		return Enrolment{}, fmt.Errorf("reopen totp enrolment: %w", err)
	}
	a.logger.InfoContext(ctx, "totp.reopened", slog.String("user_id", userID.String()))
	return enrolment, nil
}

// Confirm ends an enrolment with a code of the application. It returns the recovery codes of the
// account, this once.
func (a *Authenticator) Confirm(ctx context.Context, userID uuid.UUID, code string) ([]string, error) {
	credential, err := a.store.TOTPCredential(ctx, userID)
	switch {
	case errors.Is(err, storage.ErrNotFound):
		return nil, ErrNotEnrolled
	case err != nil:
		return nil, fmt.Errorf("confirm totp: %w", err)
	case !credential.ConfirmedAt.IsZero():
		return nil, ErrAlreadyEnabled
	}
	step, err := a.match(credential, code)
	if err != nil {
		return nil, err
	}
	codes, hashes := recovery.Generate(a.secrets)
	err = a.store.ConfirmTOTP(ctx, credential, step, hashes, a.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotEnrolled // confirmed or restarted meanwhile
	}
	if err != nil {
		return nil, fmt.Errorf("confirm totp: %w", err)
	}
	a.logger.InfoContext(ctx, "totp.enabled", slog.String("user_id", userID.String()))
	return codes, nil
}

// Verify checks the code of a sign-in and records its time step: the same code, or an older one,
// is refused afterwards. The caller limits the attempts.
func (a *Authenticator) Verify(ctx context.Context, userID uuid.UUID, code string) error {
	credential, err := a.store.TOTPCredential(ctx, userID)
	switch {
	case errors.Is(err, storage.ErrNotFound):
		return ErrNotEnabled
	case err != nil:
		return fmt.Errorf("verify totp: %w", err)
	case credential.ConfirmedAt.IsZero():
		return ErrNotEnabled
	}
	step, err := a.match(credential, code)
	if err != nil {
		return err
	}
	// The store compares with the last step: two requests with one code cannot both pass.
	err = a.store.UseTOTPStep(ctx, userID, step)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrInvalidCode
	}
	if err != nil {
		return fmt.Errorf("verify totp: %w", err)
	}
	return nil
}

// Disable removes TOTP, and the recovery codes when no passkey is left to need them. The caller
// has re-authenticated the user. It
// returns ErrStaffFactor for a member of the staff, for whom TOTP is mandatory.
func (a *Authenticator) Disable(ctx context.Context, userID uuid.UUID) error {
	roles, err := a.store.Roles(ctx, userID)
	if err != nil {
		return fmt.Errorf("disable totp: %w", err)
	}
	if (principal.Principal{UserID: userID, Roles: roles}).Staff() {
		return ErrStaffFactor
	}
	err = a.store.DeleteTOTP(ctx, userID, a.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNotEnabled
	}
	if err != nil {
		return fmt.Errorf("disable totp: %w", err)
	}
	a.logger.InfoContext(ctx, "totp.disabled", slog.String("user_id", userID.String()))
	return nil
}

// pending makes a new secret, as the user gets it and as the store keeps it.
func (a *Authenticator) pending(userID uuid.UUID, accountName string) (Enrolment, storage.TOTPCredential, error) {
	secret := a.secrets.RandomBytes(secretBytes)
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      a.issuer,
		AccountName: accountName,
		Period:      uint(period / time.Second),
		Secret:      secret,
		Digits:      digits,
		Algorithm:   algorithm,
	})
	if err != nil {
		return Enrolment{}, storage.TOTPCredential{}, fmt.Errorf("make totp secret: %w", err)
	}
	return Enrolment{URI: key.URL(), Secret: key.Secret()}, storage.TOTPCredential{
		UserID:       userID,
		SecretSealed: a.cipher.Seal(secret, aad(userID)),
		KeyID:        a.cipher.KeyID(),
		CreatedAt:    a.clock.Now(),
	}, nil
}

// match returns the time step of which code is the one, among those accepted now. Whether that
// step was used before is for the store to say.
func (a *Authenticator) match(credential storage.TOTPCredential, code string) (int64, error) {
	if credential.KeyID != a.cipher.KeyID() {
		return 0, fmt.Errorf("totp: the secret is sealed with key %q, not with the current one", credential.KeyID)
	}
	secret, err := a.cipher.Open(credential.SecretSealed, aad(credential.UserID))
	if err != nil {
		return 0, fmt.Errorf("totp: open the secret: %w", err)
	}
	encoded := base32NoPadding.EncodeToString(secret)
	// Applications show a code in two groups.
	code = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, code)
	current := a.clock.Now().Unix() / int64(period/time.Second)
	// The latest step first: two steps may share a code, and the later one refuses more.
	for step := current + skew; step >= current-skew; step-- {
		right, err := hotp.ValidateCustom(code, uint64(step), encoded, hotp.ValidateOpts{Digits: digits, Algorithm: algorithm}) //nolint:gosec // G115: the clock is long after 1970
		if errors.Is(err, otp.ErrValidateInputInvalidLength) {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("totp: check the code: %w", err)
		}
		if right {
			return step, nil
		}
	}
	return 0, ErrInvalidCode
}

func aad(userID uuid.UUID) []byte { return []byte("identity/totp/" + userID.String()) }
