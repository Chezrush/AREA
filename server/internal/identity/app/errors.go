package app

import (
	"errors"

	"github.com/Chezrush/AREA/authkit/password"
	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/secondfactor/enrolment"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// refusals are the errors of authkit as the API names them.
var refusals = []struct {
	err     error
	code    apperr.Code
	message string
}{
	{password.ErrKeyTooLong, apperr.RequestValidationFailed, "The idempotency key has more than 255 characters."},
	{password.ErrKeyReused, apperr.IdempotencyKeyReused, "This idempotency key was used with another request."},
	{password.ErrInProgress, apperr.IdempotencyInProgress, "The first request with this key is still running."},
	{password.ErrInvalidToken, apperr.AuthInvalidConfirmationToken, "This confirmation link is unknown, expired or already used."},
	{password.ErrWrongCredentials, apperr.AuthInvalidCredentials, "The email or the password is wrong."},
	{password.ErrNotConfirmed, apperr.AuthEmailNotConfirmed, "The email address is not confirmed yet."},
	{password.ErrInvalidResetToken, apperr.AuthInvalidResetToken, "This reset link is unknown, expired or already used."},
	{session.ErrNoSession, apperr.AuthUnauthenticated, "There is no live session."},
	{session.ErrReauthenticationRequired, apperr.AuthReauthenticationRequired, "Confirm who you are to do this."},
	{secondfactor.ErrChallengeExpired, apperr.AuthChallengeExpired, "Sign in with your password again."},
	{secondfactor.ErrRefused, apperr.AuthInvalidSecondStep, "The code is wrong, too old or already used."},
	{enrolment.ErrExpired, apperr.AuthChallengeExpired, "Sign in with your password again."},
	{enrolment.ErrWrongCode, apperr.AuthInvalidSecondStep, "The code is wrong, too old or already used."},
	{enrolment.ErrNotStarted, apperr.AuthEnrolmentNotStarted, "There is no enrolment to confirm: start one."},
	{totp.ErrInvalidCode, apperr.AuthInvalidSecondStep, "The code is wrong, too old or already used."},
	{totp.ErrAlreadyEnabled, apperr.AuthFactorAlreadyEnabled, "An authenticator application is already enabled."},
	{totp.ErrNotEnrolled, apperr.AuthEnrolmentNotStarted, "There is no enrolment to confirm: start one."},
	{totp.ErrNotEnabled, apperr.AuthFactorNotEnabled, "No authenticator application is enabled."},
	{totp.ErrStaffFactor, apperr.AuthFactorRequired, "A staff member keeps a second factor."},
	{recovery.ErrNotEnabled, apperr.AuthFactorNotEnabled, "No second factor is enabled."},
}

// fieldErrors is the code and the message of each invalid value.
var fieldErrors = map[password.Violation]apperr.Field{
	{Field: password.FieldEmail, Reason: password.Required}:    {Code: apperr.ValidationRequired, Message: "The email is required."},
	{Field: password.FieldEmail, Reason: password.TooLong}:     {Code: apperr.ValidationTooLong, Message: "The email has more than 254 characters."},
	{Field: password.FieldEmail, Reason: password.Format}:      {Code: apperr.ValidationFormat, Message: "The email is not an email address."},
	{Field: password.FieldEmail, Reason: password.Taken}:       {Code: apperr.AuthEmailTaken, Message: "An account already uses this email."},
	{Field: password.FieldPassword, Reason: password.Required}: {Code: apperr.ValidationRequired, Message: "The password is required."},
	{Field: password.FieldPassword, Reason: password.TooShort}: {Code: apperr.ValidationTooShort, Message: "The password has fewer than 12 characters."},
	{Field: password.FieldPassword, Reason: password.TooLong}:  {Code: apperr.ValidationTooLong, Message: "The password has more than 128 characters."},
	{Field: password.FieldPassword, Reason: password.Wrong}:    {Code: apperr.AuthInvalidCredentials, Message: "This is not the password of the registration."},
}

// apiError gives err its code of the API. An error that is not a refusal is
// returned as it is: an internal error.
func apiError(err error) error {
	if invalid, ok := errors.AsType[password.ValidationError](err); ok {
		fields := make([]apperr.Field, len(invalid))
		for i, violation := range invalid {
			fields[i] = fieldErrors[violation]
			fields[i].Pointer = "/" + string(violation.Field)
		}
		return apperr.Invalid(fields...)
	}
	if held, ok := errors.AsType[enrolment.HeldError](err); ok {
		refused := apperr.New(apperr.AuthRateLimited, "Too many attempts, try again later.")
		refused.RetryAfter = held.RetryAfter
		return refused
	}
	if errors.Is(err, password.ErrBusy) || errors.Is(err, password.ErrEmailNotSent) || errors.Is(err, enrolment.ErrCodeNotSent) {
		return apperr.Wrap(apperr.ServerUnavailable, err, "")
	}
	for _, refusal := range refusals {
		if errors.Is(err, refusal.err) {
			return apperr.New(refusal.code, refusal.message)
		}
	}
	return err
}
