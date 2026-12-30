package app

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Login checks a password and opens a session. An unknown email and a wrong
// password give the same error, after the same hashing work.
func (a *Accounts) Login(ctx context.Context, email, password string) (Session, error) {
	user, err := a.accounts.Authenticate(ctx, email, password)
	if err != nil {
		return Session{}, apiError(err)
	}
	token := verification.New(Secrets{})
	now := a.clock.Now()
	expiresAt := now.Add(a.settings.SessionTTL)
	err = a.store.CreateSession(ctx, storage.NewSession{
		ID:        uuid.NewV7(),
		UserID:    user.ID,
		TokenHash: token.Hash,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	return Session{User: user, Token: token.Value, ExpiresAt: expiresAt}, nil
}

// ValidateSession returns the live session of a token. It changes nothing.
func (a *Accounts) ValidateSession(ctx context.Context, token string) (Session, error) {
	unauthenticated := apperr.New(apperr.AuthUnauthenticated, "There is no live session.")
	if !verification.Plausible(token) {
		return Session{}, unauthenticated
	}
	session, err := a.store.Session(ctx, crypto.HashToken(token), a.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return Session{}, unauthenticated
	}
	if err != nil {
		return Session{}, fmt.Errorf("validate session: %w", err)
	}
	return Session{User: session.User, ExpiresAt: session.ExpiresAt}, nil
}

// Logout closes the session of a token. Closing it again succeeds.
func (a *Accounts) Logout(ctx context.Context, token string) error {
	if !verification.Plausible(token) {
		return nil
	}
	if err := a.store.DeleteSession(ctx, crypto.HashToken(token)); err != nil {
		return fmt.Errorf("log out: %w", err)
	}
	return nil
}
