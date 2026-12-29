package password

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"
)

// resetsAtOnce bounds the reset e-mails being prepared: the route is open to anyone.
const resetsAtOnce = 32

// RequestPasswordReset sends a reset link to the confirmed account of email, if there is one. It
// answers before looking for the account: neither the result nor the time of the call says whether
// there is one. Only a value that no account can have is refused. A link that cannot be sent is
// logged and lost: the user asks again.
func (a *Accounts) RequestPasswordReset(ctx context.Context, email, locale string) error {
	if invalid := checkEmail(email); len(invalid) > 0 {
		return invalid
	}
	select {
	case a.resets <- struct{}{}:
	default:
		a.logger.WarnContext(ctx, "password_reset.dropped")
		return nil
	}
	background := context.WithoutCancel(ctx)
	a.sending.Go(func() {
		defer func() { <-a.resets }()
		ctx, cancel := context.WithTimeout(background, abandonedSends*a.settings.SendTimeout)
		defer cancel()
		a.sendReset(ctx, email, locale)
	})
	return nil
}

// Wait returns once the reset e-mails asked for are sent or given up. Call it when no more requests
// come in, before closing the store.
func (a *Accounts) Wait() { a.sending.Wait() }

// sendReset replaces the reset of the account and sends its link. An unknown address and one that
// was never confirmed get nothing: registering again serves the latter. Nor does a member of the
// staff without TOTP, whom an administrator must revoke and grant again.
func (a *Accounts) sendReset(ctx context.Context, email, locale string) {
	account, err := a.store.Account(ctx, email)
	if notFound(err) || (err == nil && !account.Confirmed) {
		return
	}
	if err != nil {
		a.logger.ErrorContext(ctx, "password reset not prepared", slog.Any("error", err))
		return
	}
	user := slog.String("user_id", account.ID.String())
	token := verification.New(a.tokens)
	now := a.clock.Now()
	err = a.store.SavePasswordReset(ctx, storage.NewPasswordReset{
		ID: uuid.NewV7(), UserID: account.ID, TokenHash: token.Hash,
		CreatedAt: now, ExpiresAt: now.Add(a.settings.ResetTTL),
	})
	if notFound(err) {
		a.logger.WarnContext(ctx, "password_reset.refused", user)
		return
	}
	if err != nil {
		a.logger.ErrorContext(ctx, "password reset not prepared", user, slog.Any("error", err))
		return
	}
	sendCtx, cancel := context.WithTimeout(ctx, a.settings.SendTimeout)
	defer cancel()
	if err := a.mailer.SendPasswordReset(sendCtx, account.Email, locale, token.Value); err != nil {
		a.logger.ErrorContext(ctx, "password reset email not sent", user, slog.Any("error", err))
		return
	}
	a.logger.InfoContext(ctx, "password_reset.sent", user)
}

// ResetPassword gives the account of a token a new password, under the rules of registration. The
// token works once. Every session, login challenge and pending ceremony of the account is closed;
// its second factors stay, and the next sign-in asks for them.
func (a *Accounts) ResetPassword(ctx context.Context, token, password string) (storage.User, error) {
	if !verification.Plausible(token) {
		return storage.User{}, ErrInvalidResetToken
	}
	if invalid := checkNewPassword(password); len(invalid) > 0 {
		return storage.User{}, invalid
	}
	tokenHash := a.tokens.HashToken(token)
	// Looked up first: an unknown token costs no password hash.
	_, err := a.store.PasswordResetUser(ctx, tokenHash, a.clock.Now())
	if notFound(err) {
		return storage.User{}, ErrInvalidResetToken
	}
	if err != nil {
		return storage.User{}, err
	}
	passwordHash, err := a.hashPassword(ctx, password)
	if err != nil {
		return storage.User{}, err
	}
	user, err := a.store.ResetPassword(ctx, tokenHash, passwordHash, a.clock.Now())
	if notFound(err) {
		return storage.User{}, ErrInvalidResetToken
	}
	if err != nil {
		return storage.User{}, err
	}
	a.logger.InfoContext(ctx, "password_reset.done", slog.String("user_id", user.ID.String()))
	return user, nil
}

// Unchanged returns ErrWrongCredentials when the password that authenticated user has been replaced
// since. Call it after opening what the password gave, a session or a login challenge: a reset
// running at the same time cannot then leave it open.
func (a *Accounts) Unchanged(ctx context.Context, user storage.User) error {
	account, err := a.store.Account(ctx, user.Email)
	if notFound(err) {
		return ErrWrongCredentials
	}
	if err != nil {
		return err
	}
	if account.ID != user.ID || !account.PasswordChangedAt.Equal(user.PasswordChangedAt) {
		return ErrWrongCredentials
	}
	return nil
}

// checkEmail refuses a value that no account can have. A NUL byte: PostgreSQL refuses it in a text.
func checkEmail(email string) ValidationError {
	switch {
	case email == "":
		return ValidationError{{FieldEmail, Required}}
	case utf8.RuneCountInString(email) > maxEmailLength:
		return ValidationError{{FieldEmail, TooLong}}
	case strings.ContainsRune(email, 0):
		return ValidationError{{FieldEmail, Format}}
	}
	return nil
}
