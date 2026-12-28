package app

import (
	"context"
	"fmt"

	"github.com/Chezrush/AREA/authkit/session"
)

// Login checks a password and opens a session. An unknown email and a wrong
// password give the same error, after the same hashing work.
func (a *Accounts) Login(ctx context.Context, email, password string) (Session, error) {
	user, err := a.accounts.Authenticate(ctx, email, password)
	if err != nil {
		return Session{}, apiError(err)
	}
	// Never for the back-office: it has no sign-in route yet.
	opened, err := a.sessions.Open(ctx, session.Opening{UserID: user.ID})
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	return Session{
		User: user, Token: opened.Token, ExpiresAt: opened.ExpiresAt, MaxExpiresAt: opened.MaxExpiresAt,
		Level: session.OneStep,
	}, nil
}

// ValidateSession returns the live session of a token and records that it was used.
func (a *Accounts) ValidateSession(ctx context.Context, token string) (Session, error) {
	live, err := a.sessions.Validate(ctx, token)
	if err != nil {
		return Session{}, apiError(err)
	}
	result := Session{User: live.User, ExpiresAt: live.ExpiresAt, Level: live.Level}
	if live.SecondFactor != nil {
		result.SecondFactorAt = live.SecondFactor.At
	}
	return result, nil
}

// Logout closes the session of a token. Closing it again succeeds.
func (a *Accounts) Logout(ctx context.Context, token string) error {
	return apiError(a.sessions.Close(ctx, token))
}
