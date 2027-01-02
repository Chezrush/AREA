package step_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// The engine never holds a credential: connector keeps the tokens of a
// connection and is reached by user and connection ids. These tests prove
// that a token known only to connector reaches no run data, no job and no log.

// heldByConnector stands for the token of a connection.
const heldByConnector = "tok-SECRET-4f2a"

func TestRunDataNeverHoldsTheToken(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	// Connector uses the token to call the provider; it answers with outputs,
	// or fails with an error whose text mentions the token.
	e.connector.ExecuteFunc = func(req remote.ExecuteRequest) (map[string]any, error) {
		if req.ReactionID == "fails" {
			return nil, errors.New("refresh failed for " + heldByConnector)
		}
		return map[string]any{"message_id": "m-1"}, nil
	}
	ok := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("a", "send_message", map[string]any{"text": "{{ trigger.title }}"}))
	failed := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("b", "fails", map[string]any{}))
	e.drain(ctx, t)

	if s := e.state(ctx, t, ok); s.status != "succeeded" {
		t.Fatalf("run = %+v", s)
	}
	if s := e.state(ctx, t, failed); s.status != "failed" {
		t.Fatalf("run = %+v", s)
	}

	var stored string
	err := e.pool.QueryRow(ctx, `
SELECT concat_ws(' ',
    (SELECT string_agg(row_to_json(r)::text, ' ') FROM runs r),
    (SELECT string_agg(row_to_json(s)::text, ' ') FROM run_steps s),
    (SELECT string_agg(row_to_json(d)::text, ' ') FROM dead_letters d),
    (SELECT string_agg(row_to_json(v)::text, ' ') FROM reviews v),
    (SELECT string_agg(row_to_json(h)::text, ' ') FROM hook_events h),
    (SELECT string_agg(row_to_json(k)::text, ' ') FROM hooks k),
    (SELECT string_agg(row_to_json(j)::text, ' ') FROM river_job j))`).Scan(&stored)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored, "m-1") {
		t.Fatal("the dump misses the run data it should check")
	}
	if strings.Contains(stored, heldByConnector) {
		t.Errorf("the database holds the token: %s", stored)
	}

	store := runs.New(e.pool, clock.System{})
	list, _, err := store.List(ctx, e.user, runs.Filter{Limit: runs.MaxLimit})
	if err != nil {
		t.Fatal(err)
	}
	letters, _, err := store.DeadLetters(ctx, e.user, runs.MaxLimit, "", nil)
	if err != nil || len(letters) != 1 {
		t.Fatalf("dead letters = %+v, %v", letters, err)
	}
	letter, err := store.DeadLetter(ctx, e.user, letters[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	answers := []any{list, letters, letter}
	for _, id := range []uuid.UUID{ok, failed} {
		run, err := store.Get(ctx, e.user, id)
		if err != nil {
			t.Fatal(err)
		}
		answers = append(answers, run)
	}
	answered, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(answered), "m-1") {
		t.Fatal("the answers miss the run data they should check")
	}
	if strings.Contains(string(answered), heldByConnector) {
		t.Errorf("runs or dead letters answer with the token: %s", answered)
	}
	if strings.Contains(e.logs.String(), heldByConnector) {
		t.Errorf("the logs hold the token: %s", e.logs.String())
	}
}

// A field such as Token added to a request would make connector hand a
// credential to the engine.
func TestRequestsToConnectorCarryNoCredential(t *testing.T) {
	credential := regexp.MustCompile(`(?i)token|secret|password|credential|auth|bearer`)
	for _, typ := range []reflect.Type{reflect.TypeFor[remote.ExecuteRequest](), reflect.TypeFor[remote.PollRequest]()} {
		for field := range typ.Fields() {
			if name := field.Name; credential.MatchString(name) {
				t.Errorf("%s.%s looks like a credential", typ.Name(), name)
			}
		}
	}
}
