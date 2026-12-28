package app

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Chezrush/AREA/authkit/password"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// The codes of the public API, which the move to authkit must not change.
func TestEveryViolationHasItsAPICode(t *testing.T) {
	for violation, want := range map[password.Violation]apperr.Code{
		{Field: password.FieldEmail, Reason: password.Required}:    apperr.ValidationRequired,
		{Field: password.FieldEmail, Reason: password.TooLong}:     apperr.ValidationTooLong,
		{Field: password.FieldEmail, Reason: password.Format}:      apperr.ValidationFormat,
		{Field: password.FieldEmail, Reason: password.Taken}:       apperr.AuthEmailTaken,
		{Field: password.FieldPassword, Reason: password.Required}: apperr.ValidationRequired,
		{Field: password.FieldPassword, Reason: password.TooShort}: apperr.ValidationTooShort,
		{Field: password.FieldPassword, Reason: password.TooLong}:  apperr.ValidationTooLong,
		{Field: password.FieldPassword, Reason: password.Wrong}:    apperr.AuthInvalidCredentials,
	} {
		got := apperr.From(apiError(password.ValidationError{violation}))
		if got.Code != apperr.RequestValidationFailed || len(got.Fields) != 1 || got.Fields[0].Code != want ||
			got.Fields[0].Pointer != "/"+string(violation.Field) || got.Fields[0].Message == "" {
			t.Errorf("%v gives %s %+v, want %s", violation, got.Code, got.Fields, want)
		}
	}
}

func TestEveryRefusalHasItsAPICode(t *testing.T) {
	for err, want := range map[error]apperr.Code{
		password.ErrKeyTooLong:       apperr.RequestValidationFailed,
		password.ErrKeyReused:        apperr.IdempotencyKeyReused,
		password.ErrInProgress:       apperr.IdempotencyInProgress,
		password.ErrInvalidToken:     apperr.AuthInvalidConfirmationToken,
		password.ErrWrongCredentials: apperr.AuthInvalidCredentials,
		password.ErrNotConfirmed:     apperr.AuthEmailNotConfirmed,
		password.ErrBusy:             apperr.ServerUnavailable,
		password.ErrEmailNotSent:     apperr.ServerUnavailable,
	} {
		if got := apperr.From(apiError(fmt.Errorf("context: %w", err))).Code; got != want {
			t.Errorf("%v gives %s, want %s", err, got, want)
		}
	}
	other := errors.New("database is gone")
	var refusal *apperr.Error
	if got := apiError(other); !errors.Is(got, other) || errors.As(got, &refusal) {
		t.Errorf("a failure became %v", got)
	}
}
