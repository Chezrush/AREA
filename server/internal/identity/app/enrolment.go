package app

import (
	"context"

	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// startEnrolment answers the login of a member of the staff who has no TOTP.
func (a *Accounts) startEnrolment(ctx context.Context, user User, backOffice bool) (Session, error) {
	challenge, err := a.enrolments.Start(ctx, user, backOffice)
	if err != nil {
		return Session{}, apiError(err)
	}
	return Session{
		User:              user,
		SecondStep:        &secondfactor.Challenge{Token: challenge.Token, ExpiresAt: challenge.ExpiresAt},
		EnrolmentRequired: true,
	}, nil
}

// StartStaffEnrolment takes the e-mail code of an enrollment challenge and gives the secret of
// the authenticator application, this once.
func (a *Accounts) StartStaffEnrolment(ctx context.Context, challenge, emailCode string) (totp.Enrolment, error) {
	if emailCode == "" {
		return totp.Enrolment{}, codeRequired()
	}
	enrolment, err := a.enrolments.Begin(ctx, challenge, emailCode)
	return enrolment, apiError(err)
}

// ConfirmStaffEnrolment enables TOTP with a code of the application and opens the session. It
// returns the recovery codes, this once.
func (a *Accounts) ConfirmStaffEnrolment(ctx context.Context, challenge, code string) (Session, []string, error) {
	if code == "" {
		return Session{}, nil, codeRequired()
	}
	done, err := a.enrolments.Confirm(ctx, challenge, code)
	if err != nil {
		return Session{}, nil, apiError(err)
	}
	return Session{
		User: done.User, Token: done.Token, ExpiresAt: done.ExpiresAt, MaxExpiresAt: done.MaxExpiresAt,
		Level: session.TwoSteps, SecondFactorAt: done.SecondFactor.At, BackOffice: done.BackOffice,
	}, done.RecoveryCodes, nil
}

func codeRequired() error {
	return apperr.Invalid(apperr.Field{Pointer: "/code", Code: apperr.ValidationRequired, Message: "The code is required."})
}
