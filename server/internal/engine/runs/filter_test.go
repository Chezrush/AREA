package runs_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// everyRun lists all the pages of f.
func everyRun(ctx context.Context, t *testing.T, store *runs.Store, user uuid.UUID, f runs.Filter) []uuid.UUID {
	t.Helper()
	ids := []uuid.UUID{}
	f.Limit = 2
	for {
		page, next, err := store.List(ctx, user, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range page {
			ids = append(ids, r.ID)
		}
		if next == "" {
			return ids
		}
		f.Cursor = next
	}
}

func (f *fixture) finish(ctx context.Context, t *testing.T, run uuid.UUID, status, code string) uuid.UUID {
	t.Helper()
	if _, err := f.pool.Exec(ctx, `UPDATE runs SET status = $2, error_code = NULLIF($3, '') WHERE id = $1`, run.String(), status, code); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestFiltersCombineAndAgreeWithTheCounts(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, mine, other := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	at := func(hour int) time.Time { return base.Add(time.Duration(hour) * time.Hour) }
	add := func(workflow uuid.UUID, hour int, status, code string) uuid.UUID {
		return f.finish(ctx, t, f.addRun(ctx, t, user, workflow, at(hour)), status, code)
	}
	succeeded := add(mine, 0, "succeeded", "")
	refused := add(mine, 1, "failed", "provider.rejected")
	reauth := add(mine, 2, "failed", "connection.needs_reauth")
	gone := add(other, 3, "failed", "connection.not_found")
	suspended := add(other, 4, "suspended", "")
	rejected := add(other, 5, "rejected", "")
	expired := add(mine, 6, "expired", "")
	queued := add(mine, 7, "queued", "")
	f.finish(ctx, t, f.addRun(ctx, t, uuid.NewV7(), mine, at(2)), "failed", "connection.needs_reauth")
	store := runs.New(f.pool, clock.System{})

	for name, tt := range map[string]struct {
		filter runs.Filter
		want   []uuid.UUID
	}{
		"everything":            {runs.Filter{}, []uuid.UUID{queued, expired, rejected, suspended, gone, reauth, refused, succeeded}},
		"one status":            {runs.Filter{Statuses: []string{"failed"}}, []uuid.UUID{gone, reauth, refused}},
		"two statuses":          {runs.Filter{Statuses: []string{"failed", "succeeded"}}, []uuid.UUID{gone, reauth, refused, succeeded}},
		"attention":             {runs.Filter{Group: runs.Attention}, []uuid.UUID{suspended, gone, reauth}},
		"attention and failed":  {runs.Filter{Group: runs.Attention, Statuses: []string{"failed"}}, []uuid.UUID{gone, reauth}},
		"review":                {runs.Filter{Group: runs.Review}, []uuid.UUID{expired, rejected, suspended}},
		"review and expired":    {runs.Filter{Group: runs.Review, Statuses: []string{"expired", "failed"}}, []uuid.UUID{expired}},
		"review and failed":     {runs.Filter{Group: runs.Review, Statuses: []string{"failed"}}, []uuid.UUID{}},
		"start is included":     {runs.Filter{From: at(6)}, []uuid.UUID{queued, expired}},
		"end is excluded":       {runs.Filter{To: at(1)}, []uuid.UUID{succeeded}},
		"period and status":     {runs.Filter{From: at(2), To: at(3), Statuses: []string{"failed"}}, []uuid.UUID{reauth}},
		"workflows":             {runs.Filter{WorkflowIDs: []uuid.UUID{other, uuid.NewV7()}}, []uuid.UUID{rejected, suspended, gone}},
		"workflow not in found": {runs.Filter{WorkflowID: mine, WorkflowIDs: []uuid.UUID{other}}, []uuid.UUID{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := everyRun(ctx, t, store, user, tt.filter); !slices.Equal(got, tt.want) {
				t.Errorf("runs = %v, want %v", got, tt.want)
			}
		})
	}

	for name, sel := range map[string]runs.Selection{
		"everything": {},
		"period":     {From: at(1), To: at(5)},
		"workflow":   {WorkflowID: mine},
		"workflows":  {WorkflowIDs: []uuid.UUID{other}},
	} {
		t.Run("counts of "+name, func(t *testing.T) {
			c, err := store.Count(ctx, user, sel)
			if err != nil {
				t.Fatal(err)
			}
			check := func(what string, count int64, filter runs.Filter) {
				t.Helper()
				filter.Selection = sel
				if listed := everyRun(ctx, t, store, user, filter); int64(len(listed)) != count {
					t.Errorf("%s: counted %d, listed %d", what, count, len(listed))
				}
			}
			check("total", c.Total, runs.Filter{})
			check("attention", c.Attention, runs.Filter{Group: runs.Attention})
			check("review", c.Review, runs.Filter{Group: runs.Review})
			for status, count := range map[string]int64{
				"queued": c.Queued, "running": c.Running, "retrying": c.Retrying, "suspended": c.Suspended,
				"succeeded": c.Succeeded, "failed": c.Failed, "rejected": c.Rejected, "expired": c.Expired,
			} {
				check(status, count, runs.Filter{Statuses: []string{status}})
			}
		})
	}
}

func TestAPeriodThatEndsBeforeItStartsIsRefused(t *testing.T) {
	store := runs.New(newFixture(t).pool, clock.System{})
	sel := runs.Selection{From: base, To: base.Add(-time.Second)}
	_, _, listed := store.List(t.Context(), uuid.NewV7(), runs.Filter{Selection: sel, Limit: 1})
	_, counted := store.Count(t.Context(), uuid.NewV7(), sel)
	for _, err := range []error{listed, counted} {
		if period, ok := errors.AsType[*runs.PeriodError](err); !ok || period.Field != "from" {
			t.Errorf("error = %v, want a PeriodError", err)
		}
	}
}

// planNode is one node of what EXPLAIN gives.
type planNode struct {
	Type     string     `json:"Node Type"`
	Relation string     `json:"Relation Name"`
	Index    string     `json:"Index Name"`
	Plans    []planNode `json:"Plans"`
}

// reads lists the scans of the table runs and of its indexes.
func (n planNode) reads() []string {
	var found []string
	if n.Relation == "runs" || strings.HasPrefix(n.Index, "idx_runs_") {
		found = append(found, strings.TrimSpace(n.Type+" "+n.Index))
	}
	for _, child := range n.Plans {
		found = append(found, child.reads()...)
	}
	return found
}

// planner explains the queries that it runs.
type planner struct {
	db.DBTX
	t     *testing.T
	reads []string
}

func (p *planner) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	var plan []byte
	if err := p.QueryRow(ctx, "EXPLAIN (FORMAT JSON) "+sql, args...).Scan(&plan); err != nil {
		p.t.Fatalf("explain: %v", err)
	}
	var statements []struct{ Plan planNode }
	if err := json.Unmarshal(plan, &statements); err != nil {
		p.t.Fatalf("plan %s: %v", plan, err)
	}
	p.reads = statements[0].Plan.reads()
	return p.DBTX.Query(ctx, sql, args...)
}

// A page is read from the index of the user, whatever the filter: no index holds the status.
func TestAPageOfTheHistoryUsesTheIndex(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, workflow := uuid.NewV7(), uuid.NewV7()
	// 90 days of runs of this user, one in fifty of them failed, among those of nine others.
	_, err := f.pool.Exec(ctx, `
WITH e AS (
    INSERT INTO hook_events (id, hook_id, external_id, occurred_at)
    SELECT gen_random_uuid(), $1, 'bulk-' || n, now() FROM generate_series(1, 30000) AS n
    RETURNING id, split_part(external_id, '-', 2)::int AS n
)
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status, created_at)
SELECT gen_random_uuid(), $2, gen_random_uuid(),
       CASE WHEN n % 10 = 0 THEN $3::uuid ELSE ('00000000-0000-0000-0000-00000000000' || n % 10)::uuid END,
       id, CASE WHEN n % 500 = 0 THEN 'failed' ELSE 'succeeded' END,
       $4::timestamptz - n * interval '90 days' / 30000
FROM e`, f.hook.String(), workflow.String(), user.String(), base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, "ANALYZE runs"); err != nil {
		t.Fatal(err)
	}
	period := runs.Selection{From: base.AddDate(0, 0, -90), To: base}
	for name, filter := range map[string]runs.Filter{
		"every run":   {Selection: period, Limit: 50},
		"failed runs": {Selection: period, Statuses: []string{"failed"}, Limit: 50},
	} {
		t.Run(name, func(t *testing.T) {
			explained := &planner{DBTX: f.pool, t: t}
			page, _, err := runs.New(explained, clock.System{}).List(ctx, user, filter)
			if err != nil || len(page) != 50 {
				t.Fatalf("%d runs, %v", len(page), err)
			}
			usesIndex := slices.ContainsFunc(explained.reads, func(read string) bool {
				return strings.HasSuffix(read, "Index Scan idx_runs_user_id_created_at_id")
			})
			if !usesIndex || slices.Contains(explained.reads, "Seq Scan") {
				t.Errorf("runs is read by %q", explained.reads)
			}
		})
	}
}
