// Package storage is what authkit keeps: the accounts, their pending confirmations and their
// sessions. The postgres package implements it.
package storage

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// Errors of a store.
var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("an account already has this email")
)

// User is an account, without any secret.
type User struct {
	ID        uuid.UUID
	Email     string // as the user typed it
	Confirmed bool
	CreatedAt time.Time
	// PasswordChangedAt is when the password was last replaced, zero when never. Only the reads of
	// an account by its email give it.
	PasswordChangedAt time.Time
}

// Account is what registration needs to know about an existing account.
type Account struct {
	User
	PasswordHash     string
	RegistrationKey  string // idempotency key of its registration, may be empty
	RegistrationDone bool   // its confirmation email was sent
}

// NewAccount is an unconfirmed account and its confirmation token.
type NewAccount struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    string
	RegistrationKey string
	Locale          string // language of the account
	ConfirmationID  uuid.UUID
	TokenHash       []byte
	TokenExpiresAt  time.Time
	CreatedAt       time.Time
}

// Accounts reads and creates the accounts.
type Accounts interface {
	// Account returns ErrNotFound when no account has this email, whatever its case.
	Account(ctx context.Context, email string) (Account, error)
	// CreateAccount returns ErrEmailTaken when the address already has an account.
	CreateAccount(ctx context.Context, account NewAccount) (User, error)
}

// Registrations ends a registration, one way or the other.
type Registrations interface {
	CompleteRegistration(ctx context.Context, userID uuid.UUID, now time.Time) error
	// RemoveUnconfirmed deletes an account only while it is not confirmed.
	RemoveUnconfirmed(ctx context.Context, userID uuid.UUID) error
}

// Confirmations uses the confirmation tokens.
type Confirmations interface {
	// ConfirmationPasswordHash returns the password hash of the account that a
	// live token confirms, or ErrNotFound.
	ConfirmationPasswordHash(ctx context.Context, tokenHash []byte, now time.Time) (string, error)
	// ConfirmEmail uses up a live token. It returns ErrNotFound otherwise.
	ConfirmEmail(ctx context.Context, tokenHash []byte, now time.Time) error
}

// Store is all of it.
type Store interface { //nolint:iface // the port that the adapters implement and the services consume
	Accounts
	Registrations
	Confirmations
	Sessions
	Reauthentications
	PasswordResets
}
