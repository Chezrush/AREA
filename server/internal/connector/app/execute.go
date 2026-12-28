package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// maxKeyBytes is far above "<run_id>:<node_id>".
const maxKeyBytes = 512

// Execution is what the database holds of one idempotency key.
type Execution struct {
	ID     uuid.UUID
	Key    string
	UserID uuid.UUID
	// RequestHash identifies the provider, the reaction and the params.
	RequestHash []byte
	// Outputs is nil while the call runs.
	Outputs []byte
	// LeaseID names the call that holds the key until LeaseUntil.
	LeaseID    uuid.UUID
	LeaseUntil time.Time
	ExpiresAt  time.Time
}

// Executions keeps the idempotency keys of the reactions.
type Executions interface {
	// Claim tries to take the key of execution and returns what holds it
	// afterwards. A key is taken when it is free, or when it is the same request
	// and its lease expired. ErrNotFound: it was released meanwhile.
	Claim(ctx context.Context, execution Execution, now time.Time) (Execution, error)
	// Complete stores the outputs under the key, unless it has some already.
	Complete(ctx context.Context, execution Execution) error
	// Release frees the key that execution still holds without outputs.
	Release(ctx context.Context, execution Execution) error
}

// Execute runs a reaction once per idempotency key: repeating it returns the
// stored outputs without calling the provider.
func (r *Runner) Execute(ctx context.Context, reaction Component, key string) (*structpb.Struct, error) {
	provider := r.providers[reaction.ProviderID]
	component, known := provider.Reactions[reaction.ID]
	if !known {
		return nil, unknownComponent()
	}
	if fields := component.Params.Check(reaction.Params); fields != nil {
		return nil, invalidParams(fields)
	}
	// PostgreSQL cannot index a long key, and stores no null character.
	if key == "" || len(key) > maxKeyBytes || strings.ContainsRune(key, 0) {
		return nil, apperr.New(apperr.RequestInvalid, "The idempotency key is missing or unreadable.")
	}
	hash, err := digest(reaction.ProviderID, reaction.ID, reaction.Params)
	if err != nil {
		return nil, err
	}

	now := r.connections.clock.Now()
	mine := Execution{
		ID: uuid.NewV7(), Key: key, UserID: reaction.UserID, RequestHash: hash,
		LeaseID: uuid.NewV7(), LeaseUntil: now.Add(r.settings.Lease), ExpiresAt: now.Add(r.settings.Retention),
	}
	inProgress := apperr.New(apperr.IdempotencyInProgress, "The first call with this key is still running.")
	held, err := r.executions.Claim(ctx, mine, now)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil, inProgress
	case err != nil:
		return nil, err
	case held.UserID != mine.UserID || !bytes.Equal(held.RequestHash, mine.RequestHash):
		return nil, apperr.New(apperr.IdempotencyKeyReused, "The idempotency key was used for another call.")
	case held.Outputs != nil:
		outputs := &structpb.Struct{}
		if err := outputs.UnmarshalJSON(held.Outputs); err != nil {
			return nil, fmt.Errorf("decode the stored outputs: %w", err)
		}
		return outputs, nil
	case held.LeaseID != mine.LeaseID:
		return nil, inProgress
	}

	// The effect goes on when the caller gives up, so that its retry finds the
	// outputs. Half of the lease leaves time to store them before it expires.
	run, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.settings.Lease/2)
	defer cancel()
	outputs, err := r.run(run, reaction, key)

	// Not bounded by run, which may have expired.
	save, cancelSave := context.WithTimeout(context.WithoutCancel(ctx), r.connections.settings.ProviderTimeout)
	defer cancelSave()
	if err != nil {
		if released := r.executions.Release(save, mine); released != nil {
			r.connections.logger.ErrorContext(ctx, "releasing an idempotency key failed", slog.Any("error", released))
		}
		return nil, err
	}
	if mine.Outputs, err = outputs.MarshalJSON(); err == nil {
		mine.ExpiresAt = r.connections.clock.Now().Add(r.settings.Retention)
		err = r.executions.Complete(save, mine)
	}
	if err != nil {
		// The effect happened: an error would make the caller repeat it.
		r.connections.logger.ErrorContext(ctx, "storing the outputs of a reaction failed", slog.Any("error", err))
	}
	return outputs, nil
}

// run calls the handler of a reaction that Execute has checked.
func (r *Runner) run(ctx context.Context, reaction Component, key string) (*structpb.Struct, error) {
	provider := r.providers[reaction.ProviderID]
	component := provider.Reactions[reaction.ID]
	// inTime ends when one ProviderTimeout is left to ctx, which Execute bounds.
	inTime, cancel := context.WithTimeout(ctx, r.settings.Lease/2-r.connections.settings.ProviderTimeout)
	defer cancel()
	s, err := r.open(ctx, reaction, provider.OAuth)
	if err != nil {
		return nil, err
	}
	var values map[string]any
	err = r.attempt(ctx, reaction, &s, func(call catalog.Call) error {
		// Cut short, the request could have its effect without an answer, and be
		// sent again under the same key. Renewing the token may have used the time.
		if inTime.Err() != nil {
			return apperr.New(apperr.ProviderUnavailable, "Too little time was left to call the service.")
		}
		var err error
		values, err = component.Handler(ctx, call, key)
		return err
	})
	if err != nil {
		return nil, err
	}
	outputs, err := publish(component.Outputs, values)
	if err != nil {
		// The effect happened, and repeating it cannot help.
		r.connections.logger.ErrorContext(ctx, "unreadable outputs of a reaction",
			slog.String("provider", reaction.ProviderID), slog.String("component", reaction.ID))
		return &structpb.Struct{}, nil
	}
	return outputs, nil
}
