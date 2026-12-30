package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// RunSettings are the limits of polls and reactions.
type RunSettings struct {
	// BatchEvents and BatchBytes cap the events of one poll.
	BatchEvents int
	BatchBytes  int
	// Lease is how long a reaction holds its idempotency key while it runs. Half of
	// it bounds the reaction, whose request needs one ProviderTimeout of it.
	Lease time.Duration
	// Retention is how long the outputs of a reaction are kept.
	Retention time.Duration
	// OptionsTimeout bounds one request for the choices of a parameter: a user is
	// waiting for it.
	OptionsTimeout time.Duration
	// OptionsTTL is how long the choices are kept, and OptionsCapacity how many.
	OptionsTTL      time.Duration
	OptionsCapacity int
}

// Runner runs the actions and reactions of the providers, and lists the choices
// of their parameters.
type Runner struct {
	connections *Connections
	executions  Executions
	providers   map[string]catalog.Provider
	settings    RunSettings
	options     *optionCache
}

// NewRunner returns the use cases that run the components of providers, with
// the connections, the client and the clock of connections.
func NewRunner(connections *Connections, executions Executions, providers map[string]catalog.Provider, settings RunSettings) *Runner {
	return &Runner{
		connections: connections, executions: executions, providers: providers, settings: settings,
		options: newOptionCache(settings.OptionsTTL, settings.OptionsCapacity),
	}
}

// Component names one action or reaction, and who it runs for.
type Component struct {
	UserID uuid.UUID
	// ConnectionID is empty to use the connection of the user to the provider.
	// It is ignored for a provider without authentication.
	ConnectionID string
	ProviderID   string
	ID           string
	Params       map[string]any
}

// session is one call to a handler.
type session struct {
	call catalog.Call
	// stored is the state of the connection that call comes from; zero for a
	// provider without authentication.
	stored Stored
}

// open prepares the call of a handler: a usable token and the secret of the
// connection of the user.
func (r *Runner) open(ctx context.Context, component Component, oauth bool) (session, error) {
	if !oauth {
		return session{call: r.newCall(component)}, nil
	}
	stored, token, err := r.connections.usable(ctx, component.UserID, component.ProviderID, component.ConnectionID)
	if err != nil {
		return session{}, err
	}
	return r.with(component, stored, token)
}

func (r *Runner) newCall(component Component) catalog.Call {
	return catalog.Call{Client: r.connections.client, Params: component.Params, Now: r.connections.clock.Now()}
}

// with is a session that uses token, of the connection stored.
func (r *Runner) with(component Component, stored Stored, token string) (session, error) {
	s := session{call: r.newCall(component), stored: stored}
	s.call.AccessToken = token
	if stored.Tokens.Secret != nil {
		secret, err := r.connections.envelope.Open(stored.Tokens.Secret, aad.Secret(stored.ConnectionID))
		if err != nil {
			return session{}, err
		}
		s.call.Secret = string(secret)
	}
	return s, nil
}

// attempt runs call, which calls a handler, and returns the error of the contract.
//
// When the provider refuses the access token, call runs once more with another
// one: a provider may end a token before its time, and the user has nothing to do
// as long as the refresh token works. This is safe for a reaction too, which is
// otherwise never repeated here: the provider refused the request, so nothing was
// done that the second call would do twice. No other failure is retried. s then
// becomes the session of the second call, for the calls that follow.
func (r *Runner) attempt(ctx context.Context, component Component, s *session, call func(catalog.Call) error) error {
	err := call(s.call)
	if errors.Is(err, catalog.ErrTokenRejected) && s.stored.ConnectionID != (uuid.UUID{}) {
		stored, token, renewal := r.connections.replacement(ctx, component.UserID, component.ProviderID, s.stored)
		if renewal != nil {
			return renewal
		}
		if *s, err = r.with(component, stored, token); err != nil {
			return err
		}
		err = call(s.call)
	}
	if err != nil {
		return r.failure(ctx, component, *s, err)
	}
	return nil
}

// failure turns the error of a handler into the error of the contract.
func (r *Runner) failure(ctx context.Context, component Component, s session, err error) error {
	log := r.connections.logger.With(
		slog.String("provider", component.ProviderID), slog.String("component", component.ID),
		slog.String("user_id", component.UserID.String()))
	var known *apperr.Error
	limited, isLimited := rateLimit(err)
	switch {
	case errors.Is(err, catalog.ErrTokenRejected) && s.stored.ConnectionID != uuid.UUID{}:
		log.WarnContext(ctx, "the provider refuses the access token")
		return r.connections.reject(ctx, component.UserID, component.ProviderID, s.stored)
	case isLimited:
		log.WarnContext(ctx, "the provider limits the requests", slog.Duration("retry_after", limited.RetryAfter))
		return apperr.Wrap(apperr.ProviderRateLimited, limited, "The service refuses more requests for now.")
	case errors.As(err, &known):
		if known.Cause != nil {
			log = log.With(describe(known.Cause))
		}
		log.WarnContext(ctx, "the provider call failed", slog.String("code", string(known.Code)))
		return err
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		log.WarnContext(ctx, "the provider call failed", describe(err))
		return apperr.Wrap(apperr.ProviderUnavailable, err, "The service did not answer in time.")
	}
	// The URL of a request may be a secret: only the cause is logged.
	if quoted, ok := errors.AsType[*url.Error](err); ok {
		err = quoted.Err
	}
	log.ErrorContext(ctx, "the handler failed", slog.String("error", redact(err.Error(), s.call)))
	return apperr.New(apperr.ServerInternal, "")
}

// rateLimit reads a RateLimited error, returned as a value or as a pointer.
func rateLimit(err error) (catalog.RateLimitedError, bool) {
	if value, ok := errors.AsType[catalog.RateLimitedError](err); ok {
		return value, true
	}
	if pointer, ok := errors.AsType[*catalog.RateLimitedError](err); ok {
		return *pointer, true
	}
	return catalog.RateLimitedError{}, false
}

// redact hides the credentials of a call that an error may quote.
func redact(text string, call catalog.Call) string {
	for _, secret := range []string{call.Secret, call.AccessToken} {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[redacted]")
		}
	}
	return text
}

func unknownComponent() error {
	return apperr.New(apperr.WorkflowUnknownComponent, "The catalogue has no such component.")
}

func invalidParams(fields []apperr.Field) error {
	return &apperr.Error{Code: apperr.WorkflowInvalidParam, Message: "Some parameters are invalid.", Fields: fields}
}

// digest identifies values; json sorts the keys of a map.
func digest(values ...any) ([]byte, error) {
	encoded, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode for a digest: %w", err)
	}
	return crypto.Digest(encoded), nil
}

// publish keeps the declared keys of what a handler returned, in the form that
// is sent and stored: JSON values without the null character, which neither
// PostgreSQL nor the engine can keep.
func publish(declared map[string]string, outputs map[string]any) (*structpb.Struct, error) {
	published := make(map[string]any, len(declared))
	for key := range declared {
		value, ok := outputs[key]
		if !ok {
			continue
		}
		if t, isTime := value.(time.Time); isTime {
			value = t.UTC()
		}
		published[key] = value
	}
	encoded, err := json.Marshal(published)
	if err != nil {
		return nil, fmt.Errorf("encode the outputs: %w", err)
	}
	var values map[string]any
	if err := json.Unmarshal(encoded, &values); err != nil {
		return nil, fmt.Errorf("decode the outputs: %w", err)
	}
	object, ok := withoutNull(values).(map[string]any)
	if !ok {
		return nil, errors.New("the outputs are not an object")
	}
	result, err := structpb.NewStruct(object)
	if err != nil {
		return nil, fmt.Errorf("convert the outputs: %w", err)
	}
	return result, nil
}

func withoutNull(value any) any {
	switch v := value.(type) {
	case string:
		return clean(v)
	case []any:
		for i := range v {
			v[i] = withoutNull(v[i])
		}
	case map[string]any:
		cleaned := make(map[string]any, len(v))
		for key, item := range v {
			cleaned[clean(key)] = withoutNull(item)
		}
		return cleaned
	}
	return value
}

func clean(text string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", ""), "�")
}
