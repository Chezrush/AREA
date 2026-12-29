// Package events is what identity has to do after a change, such as warning a user by e-mail
// (ADR 0027). An event is written in the transaction of the change, then handled by a queue
// job, which is delivered at least once.
package events

import (
	"errors"
	"fmt"
	"time"
	"uuid"
)

// Kind names what happened.
type Kind string

// Kinds of events.
const (
	FactorReset Kind = "factor_reset" // the second factor of an account was reset
	RoleChanged Kind = "role_changed" // the platform roles of an account changed

	FactorEnabled  Kind = "factor_enabled"  // a second factor was enabled
	FactorDisabled Kind = "factor_disabled" // a second factor was removed by its user

	PasskeyAdded   Kind = "passkey_added"   // a passkey was registered
	PasskeyRemoved Kind = "passkey_removed" // a passkey was removed by its user

	PasswordChanged Kind = "password_changed" // the password was reset
)

// ErrInvalid refuses an event that cannot be handled.
var ErrInvalid = errors.New("events: invalid event")

// Event is one change of an account that has something to do afterwards.
type Event struct {
	ID     uuid.UUID // given when it is written
	Kind   Kind
	UserID uuid.UUID
	// Key is unique for a kind: writing the same change twice makes one event. Take it from the
	// change itself, such as the identifier of its audit entry.
	Key          string
	RolesAdded   []string // RoleChanged only
	RolesRemoved []string // RoleChanged only
	// FactorRemains says, for FactorDisabled and PasskeyRemoved, that the account still has another
	// second factor, so that its recovery codes are unchanged.
	FactorRemains bool
	OccurredAt    time.Time
}

// Validate returns ErrInvalid when the event lacks what its kind needs.
func (e *Event) Validate() error {
	switch {
	case e.UserID == uuid.Nil() || e.Key == "" || e.OccurredAt.IsZero():
		return fmt.Errorf("%w: %s needs a user, a key and a time", ErrInvalid, e.Kind)
	case e.Kind == FactorReset, e.Kind == FactorEnabled, e.Kind == FactorDisabled,
		e.Kind == PasskeyAdded, e.Kind == PasskeyRemoved,
		e.Kind == PasswordChanged:
		return nil
	case e.Kind == RoleChanged && len(e.RolesAdded)+len(e.RolesRemoved) > 0:
		return nil
	case e.Kind == RoleChanged:
		return fmt.Errorf("%w: %s needs a role added or removed", ErrInvalid, e.Kind)
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrInvalid, e.Kind)
	}
}
