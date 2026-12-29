package storage

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// ErrPasskeyExists refuses a credential that is already registered, to this account or another.
var ErrPasskeyExists = errors.New("this passkey is already registered")

// ErrTOTPRequired refuses to add or remove a passkey of an account that must have TOTP and has none.
var ErrTOTPRequired = errors.New("this account needs totp first")

// Passkey is a WebAuthn credential of an account.
type Passkey struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	RPID            string // the host it works on
	CredentialID    []byte
	PublicKey       []byte // COSE
	SignCount       uint32
	Transports      []string
	AAGUID          uuid.UUID
	AttestationType string
	BackupEligible  bool // it may be copied to other devices
	BackupState     bool // it is copied to other devices
	Name            string
	CreatedAt       time.Time
	LastUsedAt      time.Time // zero when never used
}

// Ceremony is a registration or an assertion that waits for the answer of an authenticator.
type Ceremony struct {
	UserID      uuid.UUID
	RPID        string
	Kind        string // "registration", "second_step" or "reauthentication"
	BindingHash []byte // digest of what the answer must come with: a session or a sign-in challenge
	SessionData []byte // what the answer is checked against
	ExpiresAt   time.Time
}

// Passkeys keeps the passkeys and their pending ceremonies.
type Passkeys interface { //nolint:iface // the port that the adapters implement and the services consume
	// WebAuthnHandle returns the user handle of an account, candidate when it had none. It
	// returns ErrNotFound when there is no such account.
	WebAuthnHandle(ctx context.Context, userID uuid.UUID, candidate []byte) ([]byte, error)
	// SaveCeremony stores a ceremony in place of the one with the same account, host, kind and
	// binding, and removes the expired ones.
	SaveCeremony(ctx context.Context, ceremony Ceremony, now time.Time) error
	// TakeCeremony removes a live ceremony and returns its session data, so that one caller gets
	// it. It returns ErrNotFound when there is none.
	TakeCeremony(ctx context.Context, userID uuid.UUID, rpID, kind string, bindingHash []byte, now time.Time) ([]byte, error)
	// CreatePasskey stores a passkey. When the account had no second factor, it stores codeHashes
	// as its recovery codes in the same transaction and says so. It reports the change in that
	// transaction. It returns ErrPasskeyExists, and ErrTOTPRequired for a member of the staff without
	// a confirmed TOTP secret, so that a ceremony begun before the first role stores nothing.
	CreatePasskey(ctx context.Context, passkey Passkey, codeHashes [][]byte) (bool, error)
	// Passkeys returns those of an account on one host, oldest first.
	Passkeys(ctx context.Context, userID uuid.UUID, rpID string) ([]Passkey, error)
	// RenamePasskey returns ErrNotFound when the account has no such passkey on this host.
	RenamePasskey(ctx context.Context, userID uuid.UUID, rpID string, passkeyID uuid.UUID, name string) error
	// DeletePasskey removes a passkey, and the recovery codes when no second factor is left, and
	// reports the change, all or nothing. It returns ErrNotFound when the account has no such passkey on this host, and, when
	// requireTOTP is set, ErrTOTPRequired if the account has no confirmed TOTP secret.
	DeletePasskey(ctx context.Context, userID uuid.UUID, rpID string, passkeyID uuid.UUID, requireTOTP bool, now time.Time) error
	// HasSecondFactor reports a confirmed TOTP secret or a passkey, on any host.
	HasSecondFactor(ctx context.Context, userID uuid.UUID) (bool, error)
}
