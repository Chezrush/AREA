// Package store_test checks the workflow queries and constraints on a real PostgreSQL.
package store_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/workflow/store/db"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
)

var now = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func newStore(t *testing.T) (*pgxpool.Pool, *db.Queries) {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	return pool, db.New(pool)
}

func newID() pgtype.UUID { return pgtype.UUID{Bytes: uuid.NewV7(), Valid: true} }

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func state(enabled bool) pgtype.Bool { return pgtype.Bool{Bool: enabled, Valid: true} }

func at(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func pgCode(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code
	}
	return ""
}

// create saves a workflow and its version 1 in one transaction, as a caller of the queries must.
func create(t *testing.T, pool *pgxpool.Pool, userID pgtype.UUID, name, graph string, when time.Time) (db.Workflow, db.WorkflowVersion, error) {
	t.Helper()
	ctx := context.Background()
	var workflow db.Workflow
	var version db.WorkflowVersion
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		workflow, err = q.CreateWorkflow(ctx, db.CreateWorkflowParams{ID: newID(), UserID: userID, Name: name, Now: at(when)})
		if err != nil {
			return err
		}
		version, err = q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
			ID: newID(), WorkflowID: workflow.ID, Version: workflow.Version, Graph: []byte(graph), Now: at(when),
		})
		return err
	})
	return workflow, version, err
}

func mustCreate(t *testing.T, pool *pgxpool.Pool, userID pgtype.UUID) (db.Workflow, db.WorkflowVersion) {
	t.Helper()
	workflow, version, err := create(t, pool, userID, "first", `{"nodes": [1]}`, now)
	if err != nil {
		t.Fatalf("create workflow: %v", err)
	}
	return workflow, version
}

// update saves the next version of a workflow in one transaction.
func update(pool *pgxpool.Pool, workflow db.Workflow, name, graph string) (db.Workflow, db.WorkflowVersion, error) {
	ctx := context.Background()
	var updated db.Workflow
	var version db.WorkflowVersion
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		updated, err = q.UpdateWorkflow(ctx, db.UpdateWorkflowParams{
			ID: workflow.ID, UserID: workflow.UserID, Name: text(name), Now: at(now.Add(time.Hour)),
		})
		if err != nil {
			return err
		}
		version, err = q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
			ID: newID(), WorkflowID: updated.ID, Version: updated.Version, Graph: []byte(graph), Now: at(now.Add(time.Hour)),
		})
		return err
	})
	return updated, version, err
}

func countVersions(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM workflow_versions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestVersionRowCannotBeUpdated(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	userID := newID()
	_, version := mustCreate(t, pool, userID)

	for _, change := range []string{
		`graph = '{"nodes": []}'`,
		`graph = graph`,
		`version = 2`,
		`id = gen_random_uuid()`,
		`workflow_id = gen_random_uuid()`,
		`created_at = now()`,
	} {
		_, err := pool.Exec(ctx, `UPDATE workflow_versions SET `+change+` WHERE id = $1`, version.ID)
		if got := pgCode(err); got != "23514" {
			t.Errorf("SET %s: code %q, want 23514 (check_violation), err %v", change, got, err)
		}
	}
	// An upsert is an update too.
	_, err := pool.Exec(ctx, `
INSERT INTO workflow_versions (id, workflow_id, version, graph) VALUES ($1, $2, 1, '{}')
ON CONFLICT (id) DO UPDATE SET graph = excluded.graph`, version.ID, version.WorkflowID)
	if got := pgCode(err); got != "23514" {
		t.Errorf("upsert: code %q, want 23514, err %v", got, err)
	}

	got, err := q.GetWorkflowVersion(ctx, db.GetWorkflowVersionParams{ID: version.ID, UserID: userID})
	if err != nil || string(got.Graph) != `{"nodes": [1]}` || got.Version != 1 {
		t.Fatalf("version after the refused updates = %d %s, %v", got.Version, got.Graph, err)
	}
}

func TestUpdateAddsAVersionAndKeepsTheEarlierOnes(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	userID := newID()
	workflow, first := mustCreate(t, pool, userID)
	if workflow.Version != 1 || workflow.Revision != 1 {
		t.Fatalf("new workflow: version %d, revision %d, want 1 and 1", workflow.Version, workflow.Revision)
	}

	updated, second, err := update(pool, workflow, "second", `{"nodes": [2]}`)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Version != 2 || updated.Revision != 2 || updated.Name != "second" || !updated.CreatedAt.Time.Equal(now) {
		t.Fatalf("updated workflow = %+v", updated)
	}

	current, err := q.GetWorkflow(ctx, db.GetWorkflowParams{ID: workflow.ID, UserID: userID})
	if err != nil || current.WorkflowVersion.ID != second.ID || string(current.WorkflowVersion.Graph) != `{"nodes": [2]}` {
		t.Fatalf("GetWorkflow() = %+v, %v, want version 2", current.WorkflowVersion, err)
	}
	old, err := q.GetWorkflowVersion(ctx, db.GetWorkflowVersionParams{ID: first.ID, UserID: userID})
	if err != nil || old.Version != 1 || string(old.Graph) != `{"nodes": [1]}` {
		t.Fatalf("GetWorkflowVersion(1) = %d %s, %v", old.Version, old.Graph, err)
	}
}

func TestConcurrentUpdatesTakeDistinctVersionNumbers(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	workflow, _ := mustCreate(t, pool, newID())

	const saves = 8
	var wg sync.WaitGroup
	for range saves {
		wg.Go(func() {
			if _, _, err := update(pool, workflow, "again", `{}`); err != nil {
				t.Errorf("update: %v", err)
			}
		})
	}
	wg.Wait()

	current, err := q.GetWorkflow(ctx, db.GetWorkflowParams{ID: workflow.ID, UserID: workflow.UserID})
	if err != nil || current.Workflow.Version != saves+1 || countVersions(t, pool) != saves+1 {
		t.Fatalf("version %d, %d rows, %v, want %d", current.Workflow.Version, countVersions(t, pool), err, saves+1)
	}
}

func TestVersionNumberIsUniquePerWorkflow(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	workflow, _ := mustCreate(t, pool, newID())
	// The second workflow also has a version 1.
	mustCreate(t, pool, workflow.UserID)

	_, err := q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
		ID: newID(), WorkflowID: workflow.ID, Version: 1, Graph: []byte(`{}`), Now: at(now),
	})
	if got := pgCode(err); got != "23505" {
		t.Fatalf("second version 1: code %q, want 23505 (unique_violation), err %v", got, err)
	}
	_, err = q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
		ID: newID(), WorkflowID: workflow.ID, Version: 0, Graph: []byte(`{}`), Now: at(now),
	})
	if got := pgCode(err); got != "23514" {
		t.Fatalf("version 0: code %q, want 23514 (check_violation), err %v", got, err)
	}
}

func TestWorkflowNeedsItsCurrentVersion(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)

	// Outside a transaction, the commit of the workflow alone is refused.
	_, err := q.CreateWorkflow(ctx, db.CreateWorkflowParams{ID: newID(), UserID: newID(), Name: "alone", Now: at(now)})
	if got := pgCode(err); got != "23503" {
		t.Fatalf("workflow without version: code %q, want 23503 (foreign_key_violation), err %v", got, err)
	}

	workflow, version := mustCreate(t, pool, newID())
	_, err = q.UpdateWorkflow(ctx, db.UpdateWorkflowParams{ID: workflow.ID, UserID: workflow.UserID, Name: text("no graph"), Now: at(now)})
	if got := pgCode(err); got != "23503" {
		t.Fatalf("new number without version: code %q, want 23503, err %v", got, err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM workflow_versions WHERE id = $1`, version.ID)
	if got := pgCode(err); got != "23503" {
		t.Fatalf("delete the current version alone: code %q, want 23503, err %v", got, err)
	}
}

func TestDeletingAWorkflowRemovesItsVersions(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	userID := newID()
	workflow, first := mustCreate(t, pool, userID)
	if _, _, err := update(pool, workflow, "second", `{}`); err != nil {
		t.Fatalf("update: %v", err)
	}
	other, _ := mustCreate(t, pool, userID)

	deleted, err := q.DeleteWorkflow(ctx, db.DeleteWorkflowParams{ID: workflow.ID, UserID: userID, Revision: 2})
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteWorkflow() = %d, %v, want 1", deleted, err)
	}
	if n := countVersions(t, pool); n != 1 {
		t.Fatalf("%d versions left, want only the one of the other workflow", n)
	}
	_, err = q.GetWorkflowVersion(ctx, db.GetWorkflowVersionParams{ID: first.ID, UserID: userID})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("version of a deleted workflow: err %v, want no rows", err)
	}
	if _, err := q.GetWorkflow(ctx, db.GetWorkflowParams{ID: other.ID, UserID: userID}); err != nil {
		t.Fatalf("other workflow: %v", err)
	}
}

func TestDeleteRefusesAWorkflowChangedSinceItWasDisabled(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	workflow, _ := mustCreate(t, pool, newID())
	setEnabled := func(enabled bool) db.Workflow {
		t.Helper()
		got, err := q.PatchWorkflow(ctx, db.PatchWorkflowParams{
			ID: workflow.ID, UserID: workflow.UserID, Enabled: state(enabled), Now: at(now),
		})
		if err != nil {
			t.Fatalf("PatchWorkflow(%v): %v", enabled, err)
		}
		return got
	}
	disabled := setEnabled(false)
	enabled := setEnabled(true)

	params := db.DeleteWorkflowParams{ID: workflow.ID, UserID: workflow.UserID, Revision: disabled.Revision}
	if deleted, err := q.DeleteWorkflow(ctx, params); err != nil || deleted != 0 {
		t.Fatalf("delete at an old revision = %d, %v, want 0", deleted, err)
	}
	params.Revision = enabled.Revision
	if deleted, err := q.DeleteWorkflow(ctx, params); err != nil || deleted != 1 {
		t.Fatalf("delete at the current revision = %d, %v, want 1", deleted, err)
	}
}

func TestAnotherUserSeesAndChangesNothing(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	workflow, version := mustCreate(t, pool, newID())
	stranger := newID()

	_, err := q.GetWorkflow(ctx, db.GetWorkflowParams{ID: workflow.ID, UserID: stranger})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("GetWorkflow: err %v, want no rows", err)
	}
	_, err = q.GetWorkflowVersion(ctx, db.GetWorkflowVersionParams{ID: version.ID, UserID: stranger})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("GetWorkflowVersion: err %v, want no rows", err)
	}
	_, err = q.UpdateWorkflow(ctx, db.UpdateWorkflowParams{ID: workflow.ID, UserID: stranger, Name: text("stolen"), Now: at(now)})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("UpdateWorkflow: err %v, want no rows", err)
	}
	_, err = q.PatchWorkflow(ctx, db.PatchWorkflowParams{ID: workflow.ID, UserID: stranger, Enabled: state(true), Now: at(now)})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("PatchWorkflow: err %v, want no rows", err)
	}
	deleted, err := q.DeleteWorkflow(ctx, db.DeleteWorkflowParams{ID: workflow.ID, UserID: stranger, Revision: workflow.Revision})
	if err != nil || deleted != 0 {
		t.Errorf("DeleteWorkflow() = %d, %v, want 0", deleted, err)
	}
	rows, err := q.ListWorkflows(ctx, db.ListWorkflowsParams{UserID: stranger, Ids: []pgtype.UUID{workflow.ID}})
	if err != nil || len(rows) != 0 {
		t.Errorf("ListWorkflows() = %d rows, %v, want none", len(rows), err)
	}
	overviews, err := q.ListWorkflowOverviews(ctx, db.ListWorkflowOverviewsParams{UserID: stranger})
	if err != nil || len(overviews) != 0 {
		t.Errorf("ListWorkflowOverviews() = %d rows, %v, want none", len(overviews), err)
	}
}

func TestPatchCreatesNoVersion(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	workflow, _ := mustCreate(t, pool, newID())

	// The same state twice still raises the revision, so that engine applies the second send.
	for i, enabled := range []bool{true, true, false} {
		got, err := q.PatchWorkflow(ctx, db.PatchWorkflowParams{
			ID: workflow.ID, UserID: workflow.UserID, Enabled: state(enabled), Now: at(now.Add(time.Hour)),
		})
		if err != nil || got.Enabled != enabled || got.Name != "first" || got.Version != 1 || got.Revision != int64(i+2) {
			t.Fatalf("PatchWorkflow(%v) = %+v, %v", enabled, got, err)
		}
	}
	// Another change has nothing to tell engine.
	got, err := q.PatchWorkflow(ctx, db.PatchWorkflowParams{
		ID: workflow.ID, UserID: workflow.UserID, Name: text("renamed"), Description: text("why"), Now: at(now),
	})
	if err != nil || got.Name != "renamed" || got.Description != "why" || got.Enabled || got.Version != 1 || got.Revision != 4 {
		t.Fatalf("PatchWorkflow(name, description) = %+v, %v", got, err)
	}
	if n := countVersions(t, pool); n != 1 {
		t.Fatalf("%d versions, want 1", n)
	}
}

func TestNameHoldsOneTo100Characters(t *testing.T) {
	pool, _ := newStore(t)
	for _, name := range []string{"a", strings.Repeat("é", 100)} {
		if _, _, err := create(t, pool, newID(), name, `{}`, now); err != nil {
			t.Errorf("name of %d characters: %v", len([]rune(name)), err)
		}
	}
	for _, name := range []string{"", strings.Repeat("a", 101)} {
		_, _, err := create(t, pool, newID(), name, `{}`, now)
		if got := pgCode(err); got != "23514" {
			t.Errorf("name of %d characters: code %q, want 23514, err %v", len(name), got, err)
		}
	}
}

func TestDescriptionHoldsAtMost280Characters(t *testing.T) {
	pool, q := newStore(t)
	workflow, _ := mustCreate(t, pool, newID())
	for length, want := range map[int]string{0: "", 280: "", 281: "23514"} {
		_, err := q.PatchWorkflow(context.Background(), db.PatchWorkflowParams{
			ID: workflow.ID, UserID: workflow.UserID, Description: text(strings.Repeat("é", length)), Now: at(now),
		})
		if got := pgCode(err); got != want || (want == "" && err != nil) {
			t.Errorf("description of %d characters: code %q, want %q, err %v", length, got, want, err)
		}
	}
}

func TestAWorkflowOlderThanTheDescriptionHasNone(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 20261224100000); err != nil {
		t.Fatalf("down: %v", err)
	}
	workflowID, userID := newID(), newID()
	if _, err := pool.Exec(ctx, `
WITH w AS (INSERT INTO workflows (id, user_id, name, enabled) VALUES ($1, $2, 'old', true) RETURNING id)
INSERT INTO workflow_versions (id, workflow_id, version, graph) SELECT gen_random_uuid(), id, 1, '{}' FROM w`, workflowID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	got, err := q.GetWorkflow(ctx, db.GetWorkflowParams{ID: workflowID, UserID: userID})
	if err != nil || got.Workflow.Name != "old" || got.Workflow.Description != "" {
		t.Fatalf("GetWorkflow() = %+v, %v", got.Workflow, err)
	}
}

func TestListsAreNewestFirstWithTheCurrentVersion(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	userID := newID()
	// Two workflows share a date: the identifier breaks the tie.
	var want []pgtype.UUID
	for _, age := range []time.Duration{3 * time.Hour, 2 * time.Hour, time.Hour, time.Hour, 0} {
		workflow, _, err := create(t, pool, userID, "w", `{}`, now.Add(-age))
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		want = append(want, workflow.ID)
	}
	slices.Reverse(want)
	mustCreate(t, pool, newID())
	const graph = `{"nodes": [{"providerId": "github"}, {"condition": {}}, {"providerId": "discord"}, {"providerId": "github"}]}`
	if _, _, err := update(pool, db.Workflow{ID: want[0], UserID: userID}, "renamed", graph); err != nil {
		t.Fatalf("update: %v", err)
	}

	overviews, err := q.ListWorkflowOverviews(ctx, db.ListWorkflowOverviewsParams{UserID: userID, Search: "NAMÉ"})
	if err != nil {
		t.Fatal(err)
	}
	var got []pgtype.UUID
	for _, row := range overviews {
		got = append(got, row.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("overviews %v, want %v", got, want)
	}
	if o := overviews[0]; !o.Matches || overviews[1].Matches || o.VersionID == overviews[1].VersionID || !slices.Equal(o.ProviderIds, []string{"github", "discord", "github"}) || len(overviews[1].ProviderIds) != 0 {
		t.Errorf("overviews = %+v", overviews)
	}

	rows, err := q.ListWorkflows(ctx, db.ListWorkflowsParams{UserID: userID, Ids: []pgtype.UUID{want[3], newID(), want[0], want[1]}})
	if err != nil {
		t.Fatal(err)
	}
	got = nil
	for _, row := range rows {
		if row.WorkflowVersion.Version != row.Workflow.Version {
			t.Errorf("listed version %d, current %d", row.WorkflowVersion.Version, row.Workflow.Version)
		}
		got = append(got, row.Workflow.ID)
	}
	if !slices.Equal(got, []pgtype.UUID{want[0], want[1], want[3]}) {
		t.Errorf("listed %v, want the first, second and fourth of %v", got, want)
	}
}
