// Package audit is the append-only log of the back-office actions (ADR 0021 point 8, ADR 0027):
// who did what, to whom, when and with what result.
//
// An entry holds identifiers and a reason, never a request or response body: no field can carry a
// password, a token or a second factor, and the free-form ones are bounded. The reason is typed by
// a person, and is the one text that nothing can check for a secret.
package audit

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"
)

// Outcome is how an audited operation ended.
type Outcome string

// The outcomes.
const (
	Succeeded Outcome = "succeeded"
	Denied    Outcome = "denied" // refused: no session, or no role that allows it
	Failed    Outcome = "failed" // any other error
)

// ErrInvalid refuses an entry, a filter or a cursor.
var ErrInvalid = errors.New("audit: invalid")

const maxReason = 1000

// The shapes of the text fields. None allows a space or an "@", so that no sentence and no e-mail
// address can be written there. A request identifier has the alphabet of X-Request-ID.
var (
	operationShape = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.]{0,99}$`)
	targetShape    = regexp.MustCompile(`^[A-Za-z0-9_.:/-]{0,200}$`)
	requestIDShape = regexp.MustCompile(`^[A-Za-z0-9_.-]{0,128}$`)
)

// Entry is one line of the log. An identifier that does not apply is uuid.Nil(), a text that does
// not apply is empty.
type Entry struct {
	ID         uuid.UUID // given when it is written
	OccurredAt time.Time
	Actor      uuid.UUID
	// NoActor says that no account acted: the command line of the server, or a sign-in that failed.
	// It is explicit, so that an actor cannot be forgotten.
	NoActor         bool
	Subject         uuid.UUID // the account acted upon
	AssistedSession uuid.UUID
	Operation       string // such as "admin.users.disable"
	Target          string // what was acted upon when it is not an account, such as "service:discord"
	Outcome         Outcome
	RequestID       string
	Approver        uuid.UUID
	Reason          string
}

// Validate returns ErrInvalid when the entry cannot be written.
func (e *Entry) Validate() error {
	switch {
	case e.OccurredAt.IsZero():
		return invalid("no time")
	case e.NoActor != (e.Actor == uuid.Nil()):
		return invalid("either an actor or NoActor")
	case !operationShape.MatchString(e.Operation):
		return invalid("operation")
	case !targetShape.MatchString(e.Target):
		return invalid("target")
	case e.Outcome != Succeeded && e.Outcome != Denied && e.Outcome != Failed:
		return invalid("outcome")
	case !requestIDShape.MatchString(e.RequestID):
		return invalid("request identifier")
	case !validReason(e.Reason):
		return invalid("reason")
	}
	return nil
}

func validReason(reason string) bool {
	return utf8.ValidString(reason) && utf8.RuneCountInString(reason) <= maxReason &&
		!strings.ContainsFunc(reason, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' })
}

func invalid(what string) error { return fmt.Errorf("%w: %s", ErrInvalid, what) }
