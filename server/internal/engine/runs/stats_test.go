package runs_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

var today = time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC)

// end gives the run its final status, took after its creation.
func (f *fixture) end(ctx context.Context, t *testing.T, run uuid.UUID, status string, took time.Duration) {
	t.Helper()
	_, err := f.pool.Exec(ctx, `UPDATE runs SET status = $2, finished_at = created_at + $3::interval WHERE id = $1`,
		run.String(), status, took)
	if err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) stats(ctx context.Context, t *testing.T, user uuid.UUID, filter runs.StatsFilter) runs.Stats {
	t.Helper()
	got, err := runs.New(f.pool, clock.NewFake(today)).Stats(ctx, user, filter)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestStatsCountsTheUsersRunsOfThePeriod(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, other := uuid.NewV7(), uuid.NewV7()
	first, second, third := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	yesterday := time.Date(2026, 12, 22, 23, 59, 59, 0, time.UTC)
	midnight := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)

	f.end(ctx, t, f.addRun(ctx, t, user, first, yesterday), "succeeded", 2*time.Second)
	f.end(ctx, t, f.addRun(ctx, t, user, first, yesterday), "failed", 4*time.Second)
	f.end(ctx, t, f.addRun(ctx, t, user, second, midnight), "failed", time.Second)
	f.end(ctx, t, f.addRun(ctx, t, user, second, midnight), "failed", time.Second)
	f.end(ctx, t, f.addRun(ctx, t, user, third, midnight), "rejected", time.Second)
	f.addRun(ctx, t, user, third, midnight) // still queued
	// Neither counts: outside the seven days, and another user's.
	f.end(ctx, t, f.addRun(ctx, t, user, first, midnight.AddDate(0, 0, -7)), "failed", time.Second)
	f.end(ctx, t, f.addRun(ctx, t, other, first, midnight), "failed", time.Second)

	got := f.stats(ctx, t, user, runs.StatsFilter{})

	if got.From != "2026-12-17" || got.To != "2026-12-23" || len(got.Days) != 7 {
		t.Fatalf("period %s to %s with %d days", got.From, got.To, len(got.Days))
	}
	if diff := cmp.Diff(runs.Counts{Total: 6, Succeeded: 1, Failed: 3, Rejected: 1}, got.Counts); diff != "" {
		t.Error(diff)
	}
	if got.FailureRate == nil || *got.FailureRate != 0.6 {
		t.Errorf("failure rate = %v, want 3 of the 5 finished runs", got.FailureRate)
	}
	if got.LongestSeconds == nil || *got.LongestSeconds != 4 {
		t.Errorf("longest = %v, want 4 seconds", got.LongestSeconds)
	}
	empty, before := got.Days[0], got.Days[5]
	if empty.Date != "2026-12-17" || empty.Counts.Total != 0 || empty.P50Seconds != nil || empty.P95Seconds != nil {
		t.Errorf("day without a run = %+v", empty)
	}
	if before.Date != "2026-12-22" || before.Counts.Total != 2 || before.P50Seconds == nil || *before.P50Seconds != 3 {
		t.Errorf("the day before = %+v", before)
	}
	want := []runs.Failures{{WorkflowID: second, Failed: 2, Finished: 2}, {WorkflowID: first, Failed: 1, Finished: 2}}
	if diff := cmp.Diff(want, got.Failing); diff != "" {
		t.Error(diff)
	}

	one := f.stats(ctx, t, user, runs.StatsFilter{WorkflowID: first})
	if one.Counts.Total != 2 || len(one.Failing) != 1 {
		t.Errorf("one workflow = %+v", one)
	}
}

func TestStatsBreaksTiesByWorkflow(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := uuid.NewV7()
	low, high := uuid.NewV7(), uuid.NewV7()
	for _, workflow := range []uuid.UUID{high, low} {
		f.end(ctx, t, f.addRun(ctx, t, user, workflow, today), "failed", time.Second)
	}

	got := f.stats(ctx, t, user, runs.StatsFilter{})

	if len(got.Failing) != 2 || got.Failing[0].WorkflowID != low {
		t.Errorf("ranking = %+v, want %s first", got.Failing, low)
	}
}

// The metrics count every run, so they match the statistics of the only user
// over a period that holds all of them.
func TestStatsAgreesWithTheMetrics(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := uuid.NewV7()
	for i, status := range []string{"succeeded", "succeeded", "failed", "expired"} {
		f.end(ctx, t, f.addRun(ctx, t, user, uuid.NewV7(), today.AddDate(0, 0, -i)), status, time.Second)
	}

	got := f.stats(ctx, t, user, runs.StatsFilter{})
	rows, err := db.New(f.pool).ReadRunStats(ctx)
	if err != nil {
		t.Fatal(err)
	}

	totals := map[string]int64{}
	for _, r := range rows {
		totals[r.Status] = r.Runs
	}
	want := map[string]int64{
		"succeeded": got.Counts.Succeeded, "failed": got.Counts.Failed,
		"rejected": got.Counts.Rejected, "expired": got.Counts.Expired,
	}
	if diff := cmp.Diff(want, totals); diff != "" {
		t.Error(diff)
	}
}

func TestStatsOfAnEmptyPeriod(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	got := f.stats(ctx, t, uuid.NewV7(), runs.StatsFilter{From: "2026-09-25", To: "2026-12-23"})

	if len(got.Days) != runs.MaxStatsDays || got.Counts.Total != 0 || got.FailureRate != nil || got.LongestSeconds != nil || got.Failing != nil {
		t.Errorf("%d days, %+v, rate %v, failing %v", len(got.Days), got.Counts, got.FailureRate, got.Failing)
	}
}

func TestStatsRefusesAPeriod(t *testing.T) {
	store := runs.New(nil, clock.NewFake(today))
	tests := map[string]struct {
		from, to, field string
	}{
		"91 days":            {"2026-09-24", "2026-12-23", "from"},
		"reversed":           {"2026-12-23", "2026-12-22", "from"},
		"after today":        {"2026-12-24", "", "from"},
		"not a day":          {"2026-02-30", "", "from"},
		"unreadable last":    {"", "tomorrow", "to"},
		"before the product": {"", "0001-01-01", "to"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := store.Stats(context.Background(), uuid.NewV7(), runs.StatsFilter{From: tt.from, To: tt.to})
			var period *runs.PeriodError
			if !errors.As(err, &period) || period.Field != tt.field {
				t.Errorf("error = %v, want one about %q", err, tt.field)
			}
		})
	}
}

func TestStatsRanksTenWorkflowsOfThePeriod(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := uuid.NewV7()
	for range 11 {
		f.end(ctx, t, f.addRun(ctx, t, user, uuid.NewV7(), today), "failed", time.Second)
	}
	// Midnight after the last day is outside the period.
	later := uuid.NewV7()
	for range 2 {
		f.end(ctx, t, f.addRun(ctx, t, user, later, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)), "failed", time.Second)
	}

	got := f.stats(ctx, t, user, runs.StatsFilter{})

	if got.Counts.Total != 11 || len(got.Failing) != 10 {
		t.Fatalf("%d runs, %d ranked", got.Counts.Total, len(got.Failing))
	}
	for _, w := range got.Failing {
		if w.WorkflowID == later {
			t.Error("a run after the period is ranked")
		}
	}
}

func TestStatsGivesThePercentilesOfADay(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, workflow := uuid.NewV7(), uuid.NewV7()
	// 1 to 21 seconds: the median is the 11th value, the 95th percentile the 20th.
	for i := range 21 {
		f.end(ctx, t, f.addRun(ctx, t, user, workflow, today), "succeeded", time.Duration(i+1)*time.Second)
	}

	day := f.stats(ctx, t, user, runs.StatsFilter{From: "2026-12-23"}).Days[0]

	if day.P50Seconds == nil || *day.P50Seconds != 11 || day.P95Seconds == nil || *day.P95Seconds != 20 {
		t.Errorf("p50 %v, p95 %v", day.P50Seconds, day.P95Seconds)
	}
}
