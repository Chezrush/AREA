package ingest_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

func TestStartQueuesARunOfTheUser(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	demand := demandOnAHook(ctx, t, pool)
	// Twice the same request is two runs: each one is asked for.
	first, err := in.Start(ctx, demand)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := in.Start(ctx, demand); err != nil || second == first {
		t.Fatalf("second run %s, %v", second, err)
	}

	var status, version, title, provider, node string
	var jobs int
	err = pool.QueryRow(ctx, `
SELECT status, workflow_version_id::text, trigger_outputs->>'title', trigger_provider_id,
       (SELECT count(*) FROM river_job WHERE args->>'run_id' = runs.id::text AND state = 'available'),
       (SELECT min(args->>'node_id') FROM river_job WHERE args->>'run_id' = runs.id::text)
FROM runs WHERE id = $1 AND user_id = $2 AND workflow_id = $3`,
		first.String(), demand.UserID.String(), demand.WorkflowID.String()).Scan(&status, &version, &title, &provider, &jobs, &node)
	if err != nil {
		t.Fatal(err)
	}
	if status != "queued" || version != demand.WorkflowVersionID.String() || title != "Bug" || provider == "" || jobs != 1 {
		t.Errorf("run %s of version %s with title %q from %q and %d jobs", status, version, title, provider, jobs)
	}
	// The hook still has the trigger of an earlier version.
	if node != demand.TriggerNodeID {
		t.Errorf("the run starts at %q, want %q", node, demand.TriggerNodeID)
	}

	demand.UserID = uuid.NewV7()
	if _, err := in.Start(ctx, demand); !errors.Is(err, ingest.ErrHookNotFound) {
		t.Errorf("another user: %v", err)
	}
}

// demandOnAHook asks for a run of a workflow whose hook was not told of the last version yet.
func demandOnAHook(ctx context.Context, t *testing.T, pool *pgxpool.Pool) ingest.Demand {
	t.Helper()
	hook := insertHook(ctx, t, pool, true)
	var user, workflow string
	if err := pool.QueryRow(ctx, `SELECT user_id::text, workflow_id::text FROM hooks WHERE id = $1`, hook.String()).Scan(&user, &workflow); err != nil {
		t.Fatal(err)
	}
	return ingest.Demand{
		UserID: uuid.MustParse(user), WorkflowID: uuid.MustParse(workflow), WorkflowVersionID: uuid.NewV7(),
		TriggerNodeID: "new_trigger", Outputs: map[string]any{"title": "Bug"},
	}
}

func TestAKeyStartsOneRun(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	demand := demandOnAHook(ctx, t, pool)
	demand.Key = "click"
	demand.Outputs = map[string]any{"title": "Bug", "count": 1.5, "tags": []any{"a", nil}, "author": map[string]any{"name": "b"}}
	if _, found, err := in.Started(ctx, demand); err != nil || found {
		t.Fatalf("before the first request: found %t, %v", found, err)
	}

	// Eight times the same click at once.
	ids, errs := make([]uuid.UUID, 8), make([]error, 8)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pgtest.Together(ctx, t, pool, len(ids), func(p *pgxpool.Pool, i int) {
		ids[i], errs[i] = ingest.New(p, q).Start(ctx, demand)
	})
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(ids, func(id uuid.UUID) bool { return id != ids[0] }) {
		t.Errorf("runs %v, want the same one", ids)
	}

	// The workflow has another version since: the request is still the same.
	demand.WorkflowVersionID, demand.TriggerNodeID = uuid.NewV7(), "newer_trigger"
	if again, err := in.Start(ctx, demand); err != nil || again != ids[0] {
		t.Errorf("repeated request: run %s, %v, want %s", again, err, ids[0])
	}
	if again, found, err := in.Started(ctx, demand); err != nil || !found || again != ids[0] {
		t.Errorf("started run %s, found %t, %v, want %s", again, found, err, ids[0])
	}

	otherValues, otherWorkflow, otherUser := demand, demandOnAHook(ctx, t, pool), demandOnAHook(ctx, t, pool)
	otherValues.Outputs = map[string]any{"title": "Bug"}
	otherWorkflow.UserID, otherWorkflow.Key, otherWorkflow.Outputs = demand.UserID, demand.Key, demand.Outputs
	for name, d := range map[string]ingest.Demand{"other values": otherValues, "another workflow": otherWorkflow} {
		if _, err := in.Start(ctx, d); !errors.Is(err, ingest.ErrKeyReused) {
			t.Errorf("%s: start = %v", name, err)
		}
		if _, _, err := in.Started(ctx, d); !errors.Is(err, ingest.ErrKeyReused) {
			t.Errorf("%s: started = %v", name, err)
		}
	}
	if n := count(ctx, t, pool, "SELECT count(*) FROM runs"); n != 1 {
		t.Errorf("%d runs, want one", n)
	}
	// The key belongs to one user.
	otherUser.Key = demand.Key
	if id, err := in.Start(ctx, otherUser); err != nil || id == ids[0] {
		t.Errorf("another user: run %s, %v", id, err)
	}
}

func TestARefusedStartFreesItsKey(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	demand := demandOnAHook(ctx, t, pool)
	demand.Key = "click"
	if _, err := ingest.New(pool, failingEnqueuer{}).Start(ctx, demand); err == nil {
		t.Fatal("no error")
	}
	if _, err := in.Start(ctx, demand); err != nil {
		t.Errorf("second request: %v", err)
	}
}

func TestStartLeavesNothingWithoutItsJob(t *testing.T) {
	ctx := context.Background()
	pool, _ := setup(t)
	if _, err := ingest.New(pool, failingEnqueuer{}).Start(ctx, demandOnAHook(ctx, t, pool)); err == nil {
		t.Fatal("no error")
	}
	if n := count(ctx, t, pool, "SELECT count(*) FROM runs") + count(ctx, t, pool, "SELECT count(*) FROM hook_events"); n != 0 {
		t.Errorf("%d rows left", n)
	}
}
