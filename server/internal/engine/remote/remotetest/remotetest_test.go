package remotetest_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
)

var (
	_ remote.Connector = (*remotetest.Connector)(nil)
	_ remote.Workflows = (*remotetest.Workflows)(nil)
)

func TestConnectorExecuteIsIdempotent(t *testing.T) {
	ctx := context.Background()
	calls := 0
	c := &remotetest.Connector{ExecuteFunc: func(remote.ExecuteRequest) (map[string]any, error) {
		calls++
		return map[string]any{"n": calls}, nil
	}}
	req := remote.ExecuteRequest{UserID: uuid.NewV7(), ProviderID: "discord", ReactionID: "send_message", IdempotencyKey: "run:2"}

	first, err := c.Execute(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	again, err := c.Execute(ctx, req)
	if err != nil || again["n"] != first["n"] {
		t.Fatalf("replay = %v, %v, want %v", again, err, first)
	}
	if len(c.Effects()) != 1 {
		t.Fatalf("effects = %d, want 1", len(c.Effects()))
	}

	other := req
	other.ReactionID = "delete_message"
	_, err = c.Execute(ctx, other)
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("same key, other request: %v, want FAILED_PRECONDITION", err)
	}
}

func TestConnectorPoll(t *testing.T) {
	ctx := context.Background()
	c := &remotetest.Connector{}
	res, err := c.Poll(ctx, remote.PollRequest{TriggerID: "new_issue"})
	if err != nil || len(res.Events) != 0 || string(res.NextCursor) != "c" {
		t.Fatalf("Poll() = %+v, %v", res, err)
	}

	want := errors.New("scripted")
	c.PollFunc = func(remote.PollRequest) (remote.PollResult, error) { return remote.PollResult{}, want }
	if _, err := c.Poll(ctx, remote.PollRequest{Cursor: []byte("c")}); !errors.Is(err, want) {
		t.Fatalf("Poll() = %v, want %v", err, want)
	}
	if p := c.Polls(); len(p) != 2 || string(p[1].Cursor) != "c" {
		t.Fatalf("polls = %+v", p)
	}
}

func TestWorkflowsGetVersion(t *testing.T) {
	ctx := context.Background()
	w := &remotetest.Workflows{}
	owner := uuid.NewV7()
	v := remote.Version{ID: uuid.NewV7(), WorkflowID: uuid.NewV7(), Number: 1}
	w.Add(owner, v)

	got, err := w.GetVersion(ctx, owner, v.ID)
	if err != nil || got.ID != v.ID {
		t.Fatalf("GetVersion() = %+v, %v", got, err)
	}
	for name, user := range map[string]uuid.UUID{"other user": uuid.NewV7(), "unknown version": owner} {
		id := v.ID
		if name == "unknown version" {
			id = uuid.NewV7()
		}
		if _, err := w.GetVersion(ctx, user, id); status.Code(err) != codes.NotFound {
			t.Errorf("%s: %v, want NOT_FOUND", name, err)
		}
	}
	if retry, _ := remote.Transient(remotetest.RateLimited(0)); !retry {
		t.Fatal("RateLimited is not transient")
	}
}
