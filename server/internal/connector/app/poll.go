package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// Event is one occurrence of an action, ready to be sent.
type Event struct {
	ExternalID string
	OccurredAt time.Time
	Outputs    *structpb.Struct
}

// Batch is the answer of a poll.
type Batch struct {
	Events  []Event
	Cursor  []byte
	HasMore bool
}

// cursor is what connector hands back to the caller of Poll.
type cursor struct {
	// Binding identifies the account, the action and the params.
	Binding []byte `json:"b"`
	// Provider is the cursor of the handler.
	Provider []byte `json:"p"`
	// After is the last event sent when the batch of Provider was too large to
	// be sent at once.
	After string `json:"a,omitempty"`
}

// Poll returns the occurrences of an action since the cursor of a previous
// poll. It changes nothing but the connection when the provider refuses it.
func (r *Runner) Poll(ctx context.Context, trigger Component, previous []byte) (Batch, error) {
	provider := r.providers[trigger.ProviderID]
	action, known := provider.Actions[trigger.ID]
	if !known {
		return Batch{}, unknownComponent()
	}
	if fields := action.Params.Check(trigger.Params); fields != nil {
		return Batch{}, invalidParams(fields)
	}
	s, err := r.open(ctx, trigger, provider.OAuth)
	if err != nil {
		return Batch{}, err
	}
	// A provider that names no account is bound to the connection.
	account := s.stored.AccountID
	if account == "" && provider.OAuth {
		account = s.stored.ConnectionID.String()
	}
	binding, err := digest(account, trigger.ProviderID, trigger.ID, trigger.Params)
	if err != nil {
		return Batch{}, err
	}
	var from cursor
	// An unreadable cursor gets a new baseline, as a cursor of another binding.
	if json.Unmarshal(previous, &from) != nil || !bytes.Equal(from.Binding, binding) {
		from = cursor{Binding: binding}
	}

	var polled catalog.Batch
	err = r.attempt(ctx, trigger, &s, func(call catalog.Call) error {
		var err error
		polled, err = action.Handler(ctx, call, from.Provider)
		return err
	})
	if err != nil {
		return Batch{}, err
	}
	if len(polled.Cursor) == 0 {
		return Batch{}, r.failure(ctx, trigger, s, errors.New("the handler returned no cursor"))
	}
	batch := Batch{}
	next := cursor{Binding: binding, Provider: polled.Cursor}
	if len(from.Provider) > 0 {
		events := polled.Events
		if from.After != "" {
			// When the event is gone, all are sent again: the caller drops the
			// ones it has stored.
			sent := 0
			for i, event := range events {
				if clean(event.ExternalID) == from.After {
					sent = i + 1
					break
				}
			}
			events = events[sent:]
		}
		size := 0
		// An event that could never be sent is dropped: keeping it would block
		// the hook.
		drop := func(reason string) {
			r.connections.logger.WarnContext(ctx, "event dropped", slog.String("reason", reason),
				slog.String("provider", trigger.ProviderID), slog.String("component", trigger.ID))
		}
		for i, event := range events {
			externalID := clean(event.ExternalID)
			if externalID == "" || event.OccurredAt.IsZero() {
				drop("no id or no time")
				continue
			}
			outputs, err := publish(action.Outputs, event.Outputs)
			if err != nil {
				drop("unreadable outputs")
				continue
			}
			eventSize := len(externalID) + proto.Size(outputs)
			if eventSize > r.settings.BatchBytes {
				drop("too large")
				continue
			}
			if len(batch.Events) == r.settings.BatchEvents || size+eventSize > r.settings.BatchBytes {
				next = cursor{Binding: binding, Provider: from.Provider, After: clean(events[i-1].ExternalID)}
				batch.HasMore = true
				break
			}
			size += eventSize
			batch.Events = append(batch.Events, Event{ExternalID: externalID, OccurredAt: event.OccurredAt, Outputs: outputs})
		}
		batch.HasMore = batch.HasMore || polled.HasMore
	}
	if batch.Cursor, err = json.Marshal(next); err != nil {
		return Batch{}, fmt.Errorf("encode the cursor: %w", err)
	}
	return batch, nil
}
