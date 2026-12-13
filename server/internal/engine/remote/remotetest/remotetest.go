// Package remotetest gives engine tests in-memory connector and workflow
// services that answer like the real ones, errors included.
package remotetest

import (
	"context"
	"maps"
	"reflect"
	"sync"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Connector is an in-memory remote.Connector. Like the real one, Execute
// answers a known idempotency key with the stored outputs and no new effect.
type Connector struct {
	// PollFunc answers Poll; nil answers an empty batch with cursor "c".
	PollFunc func(remote.PollRequest) (remote.PollResult, error)
	// ExecuteFunc performs one effect; nil returns no outputs.
	ExecuteFunc func(remote.ExecuteRequest) (map[string]any, error)

	mu      sync.Mutex
	polls   []remote.PollRequest
	effects []remote.ExecuteRequest
	done    map[string]execution
}

type execution struct {
	req     remote.ExecuteRequest
	outputs map[string]any
}

// Poll records req and answers with PollFunc.
func (c *Connector) Poll(ctx context.Context, req remote.PollRequest) (remote.PollResult, error) {
	if err := ctx.Err(); err != nil {
		return remote.PollResult{}, err
	}
	c.mu.Lock()
	c.polls = append(c.polls, req)
	c.mu.Unlock()
	if c.PollFunc == nil {
		return remote.PollResult{NextCursor: []byte("c")}, nil
	}
	return c.PollFunc(req)
}

// Execute runs ExecuteFunc once per idempotency key. The same key with
// another request is idempotency.key_reused.
func (c *Connector) Execute(ctx context.Context, req remote.ExecuteRequest) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if prev, ok := c.done[req.IdempotencyKey]; ok {
		if !reflect.DeepEqual(prev.req, req) {
			return nil, Error(apperr.IdempotencyKeyReused)
		}
		return maps.Clone(prev.outputs), nil
	}

	c.effects = append(c.effects, req)
	outputs := map[string]any{}
	if c.ExecuteFunc != nil {
		out, err := c.ExecuteFunc(req)
		if err != nil {
			return nil, err
		}
		outputs = out
	}
	if c.done == nil {
		c.done = map[string]execution{}
	}
	c.done[req.IdempotencyKey] = execution{req: req, outputs: outputs}
	return maps.Clone(outputs), nil
}

// Polls returns every Poll request, in order.
func (c *Connector) Polls() []remote.PollRequest {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]remote.PollRequest(nil), c.polls...)
}

// Effects returns the Execute requests that reached ExecuteFunc, in order:
// what a provider would have done.
func (c *Connector) Effects() []remote.ExecuteRequest {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]remote.ExecuteRequest(nil), c.effects...)
}

// Workflows is an in-memory remote.Workflows.
type Workflows struct {
	mu       sync.Mutex
	versions map[uuid.UUID]stored
	// Err, when set, answers every call.
	Err error
}

type stored struct {
	userID  uuid.UUID
	version remote.Version
}

// Add stores v as a version of userID's workflow.
func (w *Workflows) Add(userID uuid.UUID, v remote.Version) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.versions == nil {
		w.versions = map[uuid.UUID]stored{}
	}
	w.versions[v.ID] = stored{userID: userID, version: v}
}

// GetVersion returns a stored version; another user's is workflow.not_found.
func (w *Workflows) GetVersion(ctx context.Context, userID, versionID uuid.UUID) (remote.Version, error) {
	if err := ctx.Err(); err != nil {
		return remote.Version{}, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.Err != nil {
		return remote.Version{}, w.Err
	}
	s, ok := w.versions[versionID]
	if !ok || s.userID != userID {
		return remote.Version{}, Error(apperr.WorkflowNotFound)
	}
	return s.version, nil
}

// Error is the gRPC error a service answers with code.
func Error(code apperr.Code) error {
	return apperr.ToGRPC("area.remotetest", apperr.New(code, string(code)))
}

// RateLimited is provider.rate_limited with a retry delay.
func RateLimited(after time.Duration) error {
	st := status.Convert(Error(apperr.ProviderRateLimited))
	st, err := st.WithDetails(&errdetails.RetryInfo{RetryDelay: durationpb.New(after)})
	if err != nil {
		panic(err)
	}
	return st.Err()
}
