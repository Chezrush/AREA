package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"
)

// Call is what connector gives to the handler of a component.
type Call struct {
	// Client reaches the provider. It adds no credential by itself.
	Client *http.Client
	// AccessToken is a usable token of the connection; empty for a provider
	// without authentication.
	AccessToken string
	// Secret is what Module.Secret kept when the user connected; empty without it.
	Secret string
	// Params are already validated against the manifest.
	Params map[string]any
	// Now is the time of the call, from the clock of connector.
	Now time.Time
}

// Event is one occurrence of an action.
type Event struct {
	// ExternalID identifies the occurrence at the provider.
	ExternalID string
	OccurredAt time.Time
	// Outputs holds the keys that the manifest declares.
	Outputs map[string]any
}

// Batch is the answer of one poll.
type Batch struct {
	// Events are the new occurrences, oldest first.
	Events []Event
	// Cursor is where the next poll resumes; never empty.
	Cursor []byte
	// HasMore says that more events are waiting.
	HasMore bool
}

// Poll returns the occurrences since cursor. With an empty cursor, and with a
// cursor that the provider no longer accepts, it returns no event and a new
// baseline. connector binds the cursor to the account, the action and the
// params: a handler only keeps what the provider needs.
type Poll func(ctx context.Context, call Call, cursor []byte) (Batch, error)

// Execute runs a reaction and returns the keys that the manifest declares.
// idempotencyKey is given to a provider that can deduplicate with it.
type Execute func(ctx context.Context, call Call, idempotencyKey string) (map[string]any, error)

// ErrTokenRejected is returned by a handler when the provider no longer accepts
// the access token. connector then refreshes the token and calls the handler once
// more: a reaction returns it only when the provider has done nothing yet. The
// user has to authorize again when the refresh or the new token is refused too.
// Other failures are apperr errors.
var ErrTokenRejected = errors.New("the provider refuses the access token")

// ErrUnreadable is the cause of a failure when the provider accepts a request
// and its answer cannot be used.
var ErrUnreadable = errors.New("the answer is unreadable")

// StatusError is the cause of a failure when the provider refuses a request: the
// HTTP status of its answer.
type StatusError int

func (e StatusError) Error() string { return "status " + strconv.Itoa(int(e)) }

// ReasonError completes a StatusError with the code that the provider gives for its
// refusal. The user reads it: only Refused makes one.
type ReasonError string

func (e ReasonError) Error() string { return "reason " + string(e) }

// Refused is the cause of a failure when the provider refuses a request. reason
// is kept only when known lists it: what a provider answers may quote what it was
// sent, credentials included.
func Refused(status int, reason string, known ...string) error {
	if reason != "" && slices.Contains(known, reason) {
		return fmt.Errorf("%w: %w", StatusError(status), ReasonError(reason))
	}
	return StatusError(status)
}

// RateLimitedError is returned by a handler when the provider asks to wait. Status
// is that of its answer.
type RateLimitedError struct {
	RetryAfter time.Duration
	Status     int
}

func (e RateLimitedError) Error() string { return "the provider limits the requests" }
