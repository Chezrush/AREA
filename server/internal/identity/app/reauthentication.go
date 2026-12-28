package app

import (
	"context"
	"time"
)

// Reauthenticate checks the password of the user of a session and returns until
// when that session may do sensitive operations.
func (a *Accounts) Reauthenticate(ctx context.Context, token, password string) (time.Time, error) {
	until, err := a.reauth.Reauthenticate(ctx, token, a.accounts.Proof(password))
	if err != nil {
		return time.Time{}, apiError(err)
	}
	return until, nil
}

// RequireRecentAuth is what a sensitive operation calls before it does anything
// (e-mail change, account deletion, unlinking an identity, data export). It
// returns the user of the session, or refuses with
// auth.reauthentication_required when the last proof of identity is too old.
func (a *Accounts) RequireRecentAuth(ctx context.Context, token string) (User, error) {
	live, err := a.reauth.RequireRecent(ctx, token)
	if err != nil {
		return User{}, apiError(err)
	}
	return live.User, nil
}
