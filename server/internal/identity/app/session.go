package app

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Session is a live session and its user.
type Session struct {
	User User
	// Token is the secret of the client. Only Login gives it.
	Token     string
	ExpiresAt time.Time
}

// Login checks a password and opens a session. An unknown email and a wrong
// password give the same error, after the same hashing work.
func (a *Accounts) Login(ctx context.Context, email, password string) (Session, error) {
	if fields := checkLogin(email, password); len(fields) > 0 {
		return Session{}, apperr.Invalid(fields...)
	}
	account, err := a.store.Account(ctx, email)
	known := err == nil
	if errors.Is(err, ErrNotFound) {
		account.PasswordHash = a.unknownHash
	} else if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	right, err := a.verifyPassword(ctx, password, account.PasswordHash)
	switch {
	case err != nil:
		return Session{}, err
	case !known || !right:
		return Session{}, apperr.New(apperr.AuthInvalidCredentials, "The email or the password is wrong.")
	case !account.Confirmed:
		return Session{}, apperr.New(apperr.AuthEmailNotConfirmed, "The email address is not confirmed yet.")
	}

	token := crypto.NewToken()
	now := a.clock.Now()
	expiresAt := now.Add(a.settings.SessionTTL)
	err = a.store.CreateSession(ctx, storage.NewSession{
		ID:        uuid.NewV7(),
		UserID:    account.ID,
		TokenHash: crypto.HashToken(token),
		CreatedAt: now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	return Session{User: account.User, Token: token, ExpiresAt: expiresAt}, nil
}

// ValidateSession returns the live session of a token. It changes nothing.
func (a *Accounts) ValidateSession(ctx context.Context, token string) (Session, error) {
	unauthenticated := apperr.New(apperr.AuthUnauthenticated, "There is no live session.")
	if token == "" || len(token) > maxTokenLength {
		return Session{}, unauthenticated
	}
	session, err := a.store.Session(ctx, crypto.HashToken(token), a.clock.Now())
	if errors.Is(err, ErrNotFound) {
		return Session{}, unauthenticated
	}
	if err != nil {
		return Session{}, fmt.Errorf("validate session: %w", err)
	}
	return Session{User: session.User, ExpiresAt: session.ExpiresAt}, nil
}

// Logout closes the session of a token. Closing it again succeeds.
func (a *Accounts) Logout(ctx context.Context, token string) error {
	if token == "" || len(token) > maxTokenLength {
		return nil
	}
	if err := a.store.DeleteSession(ctx, crypto.HashToken(token)); err != nil {
		return fmt.Errorf("log out: %w", err)
	}
	return nil
}
