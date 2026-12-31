package password

import (
	"errors"
	"strings"

	"github.com/Chezrush/AREA/authkit/storage"
)

// Refusals and failures. The caller turns them into its own error model; any
// other error is a failure of the store or of the caller's context.
var (
	ErrKeyTooLong        = errors.New("password: idempotency key too long")
	ErrKeyReused         = errors.New("password: idempotency key used with another request")
	ErrInProgress        = errors.New("password: a request with this key is still running")
	ErrInvalidToken      = errors.New("password: unknown, expired or used confirmation token")
	ErrWrongCredentials  = errors.New("password: wrong email or password")
	ErrNotConfirmed      = errors.New("password: email not confirmed")
	ErrBusy              = errors.New("password: no hashing slot before the request ended")
	ErrEmailNotSent      = errors.New("password: confirmation email not sent")
	ErrInvalidResetToken = errors.New("password: unknown, expired or used reset token")
)

// Field is the value that a violation is about.
type Field string

// Fields of the requests.
const (
	FieldEmail    Field = "email"
	FieldPassword Field = "password"
)

// Reason is why a value is refused.
type Reason string

// Reasons.
const (
	Required Reason = "required"
	Format   Reason = "format"
	TooShort Reason = "too_short"
	TooLong  Reason = "too_long"
	Taken    Reason = "taken" // another account has this email
	Wrong    Reason = "wrong" // not the password of the registration
)

// Violation is one invalid value.
type Violation struct {
	Field  Field
	Reason Reason
}

// ValidationError lists the values that are refused, the email first.
type ValidationError []Violation

func (v ValidationError) Error() string {
	parts := make([]string, len(v))
	for i, violation := range v {
		parts[i] = string(violation.Field) + " " + string(violation.Reason)
	}
	return "password: invalid values: " + strings.Join(parts, ", ")
}

func emailTaken() error { return ValidationError{{FieldEmail, Taken}} }

// notFound tells whether a store has nothing for the request.
func notFound(err error) bool { return errors.Is(err, storage.ErrNotFound) }
