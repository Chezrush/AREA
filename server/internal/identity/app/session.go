package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/Chezrush/AREA/authkit/password"
	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/session"
)

// Login checks a password and opens a session. An unknown email and a wrong
// password give the same error, after the same hashing work. An account with a second factor gets
// a login challenge and no session: CompleteSecondStep opens it. A member of the staff without
// TOTP gets the challenge of a first enrollment and an e-mail code, whatever other factor they have.
//
// backOffice asks for a back-office session, which only a member of the staff gets, after a second
// step. Every other account is refused as with a wrong password, even a right one.
func (a *Accounts) Login(ctx context.Context, email, secret string, backOffice bool) (Session, error) {
	user, err := a.accounts.Authenticate(ctx, email, secret)
	if backOffice && errors.Is(err, password.ErrNotConfirmed) {
		err = password.ErrWrongCredentials
	}
	if err != nil {
		return Session{}, apiError(err)
	}
	mustEnroll, err := a.enrolments.Required(ctx, user.ID)
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	if mustEnroll {
		return a.startEnrolment(ctx, user, backOffice)
	}
	challenge, err := a.second.Challenge(ctx, user.ID, backOffice)
	if errors.Is(err, session.ErrBackOfficeRefused) {
		return Session{}, apiError(password.ErrWrongCredentials)
	}
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	if challenge != nil {
		if err := a.accounts.Unchanged(ctx, user); err != nil {
			return Session{}, apiError(err)
		}
		return Session{User: user, SecondStep: challenge}, nil
	}
	// Never for the back-office: Challenge gives no nil challenge for it.
	opened, err := a.sessions.Open(ctx, session.Opening{UserID: user.ID})
	if err != nil {
		return Session{}, fmt.Errorf("log in: %w", err)
	}
	// A password reset since the check has closed the sessions: this one must not outlive it.
	if err := a.accounts.Unchanged(ctx, user); err != nil {
		if closeErr := a.sessions.Close(ctx, opened.Token); closeErr != nil {
			return Session{}, fmt.Errorf("log in: %w", closeErr)
		}
		return Session{}, apiError(err)
	}
	return Session{
		User: user, Token: opened.Token, ExpiresAt: opened.ExpiresAt, MaxExpiresAt: opened.MaxExpiresAt,
		Level: session.OneStep,
	}, nil
}

// CompleteSecondStep passes the second step of a login challenge and opens its session.
func (a *Accounts) CompleteSecondStep(ctx context.Context, challenge, method string, proof secondfactor.Proof) (Session, error) {
	if err := requireProof(method, proof); err != nil {
		return Session{}, err
	}
	done, err := a.second.Complete(ctx, challenge, method, proof)
	if method == session.Passkey && errors.Is(err, secondfactor.ErrRefused) {
		return Session{}, passkeyRefused()
	}
	if err != nil {
		return Session{}, apiError(err)
	}
	return Session{
		User: done.User, Token: done.Token, ExpiresAt: done.ExpiresAt, MaxExpiresAt: done.MaxExpiresAt,
		Level: session.TwoSteps, SecondFactorAt: done.SecondFactor.At, BackOffice: done.BackOffice,
	}, nil
}

// ValidateSession returns the live session of a token and records that it was used.
func (a *Accounts) ValidateSession(ctx context.Context, token string) (Session, error) {
	live, err := a.sessions.Validate(ctx, token)
	if err != nil {
		return Session{}, apiError(err)
	}
	result := Session{
		User: live.User, ExpiresAt: live.ExpiresAt, Level: live.Level,
		BackOffice: live.BackOffice, Roles: live.Roles,
	}
	if live.SecondFactor != nil {
		result.SecondFactorAt = live.SecondFactor.At
	}
	return result, nil
}

// Logout closes the session of a token. Closing it again succeeds.
func (a *Accounts) Logout(ctx context.Context, token string) error {
	return apiError(a.sessions.Close(ctx, token))
}
