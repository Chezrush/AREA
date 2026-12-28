package ingest_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
)

func TestStartQueuesARunOfTheUser(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, true)
	var user, workflow string
	if err := pool.QueryRow(ctx, `SELECT user_id::text, workflow_id::text FROM hooks WHERE id = $1`, hook.String()).Scan(&user, &workflow); err != nil {
		t.Fatal(err)
	}
	demand := ingest.Demand{
		UserID: uuid.MustParse(user), WorkflowID: uuid.MustParse(workflow), WorkflowVersionID: uuid.NewV7(),
		Outputs: map[string]any{"title": "Bug"},
	}
	// Twice the same request is two runs: each one is asked for.
	first, err := in.Start(ctx, demand)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := in.Start(ctx, demand); err != nil || second == first {
		t.Fatalf("second run %s, %v", second, err)
	}

	var status, version, title, provider string
	var jobs int
	err = pool.QueryRow(ctx, `
SELECT status, workflow_version_id::text, trigger_outputs->>'title', trigger_provider_id,
       (SELECT count(*) FROM river_job WHERE args->>'run_id' = runs.id::text AND state = 'available')
FROM runs WHERE id = $1 AND user_id = $2 AND workflow_id = $3`, first.String(), user, workflow).Scan(&status, &version, &title, &provider, &jobs)
	if err != nil {
		t.Fatal(err)
	}
	if status != "queued" || version != demand.WorkflowVersionID.String() || title != "Bug" || provider == "" || jobs != 1 {
		t.Errorf("run %s of version %s with title %q from %q and %d jobs", status, version, title, provider, jobs)
	}

	demand.UserID = uuid.NewV7()
	if _, err := in.Start(ctx, demand); !errors.Is(err, ingest.ErrHookNotFound) {
		t.Errorf("another user: %v", err)
	}
}

func TestStartLeavesNothingWithoutItsJob(t *testing.T) {
	ctx := context.Background()
	pool, _ := setup(t)
	hook := insertHook(ctx, t, pool, true)
	var user, workflow string
	if err := pool.QueryRow(ctx, `SELECT user_id::text, workflow_id::text FROM hooks WHERE id = $1`, hook.String()).Scan(&user, &workflow); err != nil {
		t.Fatal(err)
	}
	_, err := ingest.New(pool, failingEnqueuer{}).Start(ctx, ingest.Demand{UserID: uuid.MustParse(user), WorkflowID: uuid.MustParse(workflow), WorkflowVersionID: uuid.NewV7()})
	if err == nil {
		t.Fatal("no error")
	}
	if n := count(ctx, t, pool, "SELECT count(*) FROM runs") + count(ctx, t, pool, "SELECT count(*) FROM hook_events"); n != 0 {
		t.Errorf("%d rows left", n)
	}
}
