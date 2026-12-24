package runs

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// Bounds of a statistics period, in days.
const (
	DefaultStatsDays = 7
	MaxStatsDays     = 90
)

const (
	// maxFailingWorkflows bounds the ranking of the workflows that fail.
	maxFailingWorkflows = 10
	// minStatsYear keeps a period within the years that a date of the API can write.
	minStatsYear = 2000
)

// PeriodError means a period that cannot be counted.
type PeriodError struct {
	Field   string // "from" or "to"
	Message string
}

func (e *PeriodError) Error() string { return "runs: " + e.Field + ": " + e.Message }

// StatsFilter selects the runs to count. Days are "YYYY-MM-DD", in UTC.
type StatsFilter struct {
	From       string    // empty: DefaultStatsDays up to To
	To         string    // empty: today
	WorkflowID uuid.UUID // zero: every workflow
}

// Counts counts runs by final status.
type Counts struct {
	Total     int64 // runs not finished included
	Succeeded int64
	Failed    int64
	Rejected  int64
	Expired   int64
}

// Day is one day of a period. The percentiles are nil when no run of the day finished.
type Day struct {
	Date       string
	Counts     Counts
	P50Seconds *float64
	P95Seconds *float64
}

// Failures is a workflow that failed during a period.
type Failures struct {
	WorkflowID uuid.UUID
	Failed     int64
	Finished   int64
}

// Stats is the activity of a user over a period.
type Stats struct {
	From        string
	To          string
	Counts      Counts
	FailureRate *float64 // failed over finished runs; nil when none finished
	// LongestSeconds is the longest time from creation to final status; nil when none finished.
	LongestSeconds *float64
	Days           []Day // every day of the period, oldest first
	Failing        []Failures
}

// Stats counts the user's runs over a period. A run counts on the day it was
// created.
func (s *Store) Stats(ctx context.Context, userID uuid.UUID, f StatsFilter) (Stats, error) {
	from, to, err := s.period(f)
	if err != nil {
		return Stats{}, err
	}
	q := db.New(s.db)
	user := pgUUID(userID)
	workflow := pgtype.UUID{Bytes: f.WorkflowID, Valid: f.WorkflowID != uuid.UUID{}}
	start := pgtype.Timestamptz{Time: from, Valid: true}
	end := pgtype.Timestamptz{Time: to.AddDate(0, 0, 1), Valid: true}

	rows, err := q.ReadUserRunDays(ctx, db.ReadUserRunDaysParams{
		UserID: user, CreatedFrom: start, CreatedBefore: end, WorkflowID: workflow,
	})
	if err != nil {
		return Stats{}, fmt.Errorf("runs: count by day: %w", err)
	}
	failing, err := q.ReadUserFailingWorkflows(ctx, db.ReadUserFailingWorkflowsParams{
		UserID: user, CreatedFrom: start, CreatedBefore: end, WorkflowID: workflow, RowLimit: maxFailingWorkflows,
	})
	if err != nil {
		return Stats{}, fmt.Errorf("runs: rank failing workflows: %w", err)
	}

	stats := Stats{From: from.Format(time.DateOnly), To: to.Format(time.DateOnly)}
	byDay := make(map[string]db.ReadUserRunDaysRow, len(rows))
	for _, r := range rows {
		byDay[r.Day.Time.Format(time.DateOnly)] = r
	}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		day := Day{Date: d.Format(time.DateOnly)}
		if r, ok := byDay[day.Date]; ok {
			day.Counts = Counts{Total: r.Total, Succeeded: r.Succeeded, Failed: r.Failed, Rejected: r.Rejected, Expired: r.Expired}
			day.P50Seconds, day.P95Seconds = seconds(r.P50Seconds), seconds(r.P95Seconds)
			if longest := seconds(r.LongestSeconds); longest != nil &&
				(stats.LongestSeconds == nil || *longest > *stats.LongestSeconds) {
				stats.LongestSeconds = longest
			}
		}
		stats.Counts.Total += day.Counts.Total
		stats.Counts.Succeeded += day.Counts.Succeeded
		stats.Counts.Failed += day.Counts.Failed
		stats.Counts.Rejected += day.Counts.Rejected
		stats.Counts.Expired += day.Counts.Expired
		stats.Days = append(stats.Days, day)
	}
	c := stats.Counts
	if finished := c.Succeeded + c.Failed + c.Rejected + c.Expired; finished > 0 {
		rate := float64(c.Failed) / float64(finished)
		stats.FailureRate = &rate
	}
	for _, r := range failing {
		stats.Failing = append(stats.Failing, Failures{WorkflowID: r.WorkflowID.Bytes, Failed: r.Failed, Finished: r.Finished})
	}
	return stats, nil
}

// period gives the first and last day of f, both at midnight UTC.
func (s *Store) period(f StatsFilter) (from, to time.Time, err error) {
	day := func(field, value string, fallback time.Time) (time.Time, error) {
		if value == "" {
			return fallback, nil
		}
		d, err := time.Parse(time.DateOnly, value)
		if err != nil || d.Year() < minStatsYear {
			return d, &PeriodError{Field: field, Message: "not a day written YYYY-MM-DD, from the year 2000"}
		}
		return d, nil
	}
	now := s.clock.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if to, err = day("to", f.To, today); err != nil {
		return from, to, err
	}
	if from, err = day("from", f.From, to.AddDate(0, 0, 1-DefaultStatsDays)); err != nil {
		return from, to, err
	}
	switch {
	case from.After(to):
		return from, to, &PeriodError{Field: "from", Message: "after the last day of the period"}
	case from.Before(to.AddDate(0, 0, 1-MaxStatsDays)):
		return from, to, &PeriodError{Field: "from", Message: "the period is longer than 90 days"}
	}
	return from, to, nil
}

// seconds reads a duration of the query, -1 when there is none.
func seconds(v float64) *float64 {
	if v < 0 {
		return nil
	}
	return &v
}
