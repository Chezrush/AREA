package step_test

import (
	"context"
	"testing"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

func TestOnlyAFailedRunLeavesADeadLetter(t *testing.T) {
	for name, tt := range map[string]struct {
		code apperr.Code // empty: the reaction succeeds
		// attempts of the reaction before the run ends.
		attempts int
	}{
		"exhausted": {apperr.ProviderUnavailable, maxAttempts},
		"permanent": {apperr.ConnectionNeedsReauth, 1},
		"succeeded": {"", 1},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
				if tt.code == "" {
					return map[string]any{}, nil
				}
				return nil, remotetest.Error(tt.code)
			}
			runID := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("a", "send_message", map[string]any{"text": "{{ trigger.title }}"}))
			if err := e.work(ctx, runID.String(), "t", 0); err != nil {
				t.Fatal(err)
			}
			store := runs.New(e.pool, clock.System{})
			for attempt := 1; attempt <= tt.attempts; attempt++ {
				if kept, _, err := store.DeadLetters(ctx, e.user, 10, "", nil); err != nil || len(kept) != 0 {
					t.Fatalf("before attempt %d: %+v, %v", attempt, kept, err)
				}
				if err := e.work(ctx, runID.String(), "a", attempt); err != nil {
					t.Fatal(err)
				}
			}
			// Delivered again once the run has ended.
			if err := e.work(ctx, runID.String(), "a", tt.attempts); err != nil {
				t.Fatal(err)
			}

			kept, _, err := store.DeadLetters(ctx, e.user, 10, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			if tt.code == "" {
				if len(kept) != 0 {
					t.Errorf("a run that succeeded left %+v", kept)
				}
				return
			}
			if len(kept) != 1 || kept[0].RunID != runID || kept[0].NodeID != "a" || kept[0].Attempts != tt.attempts || kept[0].ErrorCode != string(tt.code) || !kept[0].CreatedAt.Equal(now) {
				t.Fatalf("dead letters = %+v", kept)
			}
			if letter, err := store.DeadLetter(ctx, e.user, kept[0].ID); err != nil || letter.Inputs["text"] != "Bug" {
				t.Errorf("dead letter = %+v, %v", letter, err)
			}
			if s := e.state(ctx, t, runID); s.status != "failed" {
				t.Errorf("run = %+v", s)
			}
		})
	}
}
