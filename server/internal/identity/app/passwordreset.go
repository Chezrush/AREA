package app

import "context"

// RequestPasswordReset sends a reset link to the confirmed account of email, if there is one. It
// answers before looking for it.
func (a *Accounts) RequestPasswordReset(ctx context.Context, email, locale string) error {
	return apiError(a.accounts.RequestPasswordReset(ctx, email, locale))
}

// ResetPassword gives the account of a reset token a new password, closes what is open for it and
// keeps its second factors.
func (a *Accounts) ResetPassword(ctx context.Context, token, secret string) (User, error) {
	user, err := a.accounts.ResetPassword(ctx, token, secret)
	return user, apiError(err)
}

// Wait returns once the reset e-mails asked for are sent or given up.
func (a *Accounts) Wait() { a.accounts.Wait() }
