package poll_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/poll"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

var now = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

type env struct {
	pool      *pgxpool.Pool
	connector *remotetest.Connector
	worker    *poll.Worker
	user      uuid.UUID
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &remotetest.Connector{}
	return &env{
		pool:      pool,
		connector: c,
		worker:    poll.New(pool, c, ingest.New(pool, q), clock.NewFake(now), slog.New(slog.DiscardHandler), 3),
		user:      uuid.NewV7(),
	}
}

// addHook stores an enabled hook without a connection, with cursor (nil: never polled).
func (e *env) addHook(ctx context.Context, t *testing.T, cursor []byte) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := e.pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, params, enabled, poll_interval, next_poll_at, cursor)
VALUES ($1, gen_random_uuid(), 1, $2, gen_random_uuid(), 'trigger', 'github', 'new_issue',
        '{"repo": "a/b"}', true, interval '1 minute', $3, $4)`, id.String(), e.user.String(), now.Add(time.Minute), cursor)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type hookState struct {
	cursor        string
	cursorVersion int64
	nextPollAt    time.Time
	runs          int
	steps         int
}

func (e *env) state(ctx context.Context, t *testing.T, id uuid.UUID) hookState {
	t.Helper()
	var s hookState
	var cursor []byte
	err := e.pool.QueryRow(ctx, `
SELECT h.cursor, h.cursor_version, h.next_poll_at,
       (SELECT count(*) FROM runs r JOIN hook_events ev ON ev.id = r.hook_event_id WHERE ev.hook_id = h.id),
       (SELECT count(*) FROM river_job WHERE kind = 'engine.step')
FROM hooks h WHERE h.id = $1`, id.String()).Scan(&cursor, &s.cursorVersion, &s.nextPollAt, &s.runs, &s.steps)
	if err != nil {
		t.Fatal(err)
	}
	s.cursor = string(cursor)
	return s
}

func (e *env) work(ctx context.Context, id uuid.UUID) error {
	return e.worker.Work(ctx, &queue.Job[jobs.PollArgs]{Attempt: 1, MaxAttempts: 1, Args: jobs.PollArgs{HookID: id.String()}})
}

func events(ids ...string) []ingest.Event {
	var out []ingest.Event
	for _, id := range ids {
		out = append(out, ingest.Event{ExternalID: id, OccurredAt: now, Outputs: map[string]any{"title": "issue " + id}})
	}
	return out
}

func TestFirstPollOnlySetsTheBaseline(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, nil)
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
		return remote.PollResult{Events: events("old"), NextCursor: []byte("c1")}, nil
	}

	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, id); s.cursor != "c1" || s.cursorVersion != 1 || s.runs != 0 || s.steps != 0 {
		t.Fatalf("after the first poll: %+v", s)
	}
	p := e.connector.Polls()[0]
	if p.UserID != e.user || p.ConnectionID != (uuid.UUID{}) || p.TriggerID != "new_issue" || p.Params["repo"] != "a/b" || p.Cursor != nil {
		t.Fatalf("poll request = %+v", p)
	}
}

func TestNewEventsStartRunsOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
		return remote.PollResult{Events: events("1", "2"), NextCursor: []byte("c2")}, nil
	}

	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, id); s.cursor != "c2" || s.runs != 2 || s.steps != 2 || !s.nextPollAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("after a poll with two events: %+v", s)
	}
	// The same page again, as after a crash before the job finished.
	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, id); s.runs != 2 || s.steps != 2 {
		t.Fatalf("a replayed page created runs: %+v", s)
	}
	if got := string(e.connector.Polls()[1].Cursor); got != "c2" {
		t.Fatalf("second poll from cursor %q, want c2", got)
	}
}

func TestMorePagesPollAgainNow(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
		return remote.PollResult{Events: events("1"), NextCursor: []byte("c2"), HasMore: true}, nil
	}
	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, id); !s.nextPollAt.Equal(now) {
		t.Fatalf("next_poll_at = %v, want now", s.nextPollAt)
	}
}

func TestFailedPollChangesNothing(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		cancel bool
	}{
		{"transient", remotetest.Error(apperr.ProviderUnavailable), false},
		{"permanent", remotetest.Error(apperr.ConnectionNeedsReauth), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			id := e.addHook(ctx, t, []byte("c1"))
			before := e.state(ctx, t, id)
			e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) { return remote.PollResult{}, tt.err }

			err := e.work(ctx, id)
			if err == nil || queue.IsCancel(err) != tt.cancel {
				t.Fatalf("Work() = %v, want cancel %t", err, tt.cancel)
			}
			if after := e.state(ctx, t, id); after != before {
				t.Fatalf("state changed: %+v -> %+v", before, after)
			}
		})
	}
}

func TestCursorMovedMeanwhileMakesItPollAgain(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	calls := 0
	e.connector.PollFunc = func(req remote.PollRequest) (remote.PollResult, error) {
		calls++
		if calls == 1 {
			// Another writer, such as SetHook clearing the cursor, wins the race.
			if _, err := e.pool.Exec(ctx, `UPDATE hooks SET cursor = 'other', cursor_version = cursor_version + 1 WHERE id = $1`, id.String()); err != nil {
				t.Fatal(err)
			}
		}
		return remote.PollResult{Events: events("1"), NextCursor: []byte("from-" + string(req.Cursor))}, nil
	}

	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	polls := e.connector.Polls()
	if len(polls) != 2 || string(polls[1].Cursor) != "other" {
		t.Fatalf("polls = %+v, want a second poll from the new cursor", polls)
	}
	if s := e.state(ctx, t, id); s.cursor != "from-other" || s.cursorVersion != 2 || s.runs != 1 {
		t.Fatalf("state = %+v", s)
	}
}

func TestFailureOfTheOldTriggerPollsTheNewOne(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	e.connector.PollFunc = func(req remote.PollRequest) (remote.PollResult, error) {
		if req.TriggerID == "new_issue" {
			if _, err := e.pool.Exec(ctx, `UPDATE hooks SET trigger_id = 'new_pr', cursor = NULL, cursor_version = cursor_version + 1 WHERE id = $1`, id.String()); err != nil {
				t.Fatal(err)
			}
			return remote.PollResult{}, remotetest.Error(apperr.ProviderUnavailable)
		}
		return remote.PollResult{NextCursor: []byte("baseline")}, nil
	}

	if err := e.work(ctx, id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, id); s.cursor != "baseline" || s.runs != 0 {
		t.Fatalf("state = %+v, want the baseline of the new trigger", s)
	}
}

func TestEndlessConflictsGiveUp(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
		if _, err := e.pool.Exec(ctx, `UPDATE hooks SET cursor_version = cursor_version + 1 WHERE id = $1`, id.String()); err != nil {
			t.Fatal(err)
		}
		return remote.PollResult{NextCursor: []byte("c2")}, nil
	}
	if err := e.work(ctx, id); err == nil {
		t.Fatal("Work() = nil, want an error after repeated conflicts")
	}
	if n := len(e.connector.Polls()); n != 3 {
		t.Fatalf("%d polls, want 3", n)
	}
}

func TestNothingToPoll(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	disabled := e.addHook(ctx, t, []byte("c1"))
	if _, err := e.pool.Exec(ctx, `UPDATE hooks SET enabled = false WHERE id = $1`, disabled.String()); err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]uuid.UUID{"disabled hook": disabled, "unknown hook": uuid.NewV7()} {
		if err := e.work(ctx, id); err != nil {
			t.Errorf("%s: Work() = %v", name, err)
		}
	}
	if n := len(e.connector.Polls()); n != 0 {
		t.Fatalf("%d polls, want none", n)
	}

	err := e.worker.Work(ctx, &queue.Job[jobs.PollArgs]{Args: jobs.PollArgs{HookID: "nope"}})
	if !queue.IsCancel(err) {
		t.Fatalf("bad hook id: %v, want a cancelled job", err)
	}
}

func TestNoCursorFromConnectorIsRefused(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) { return remote.PollResult{}, nil }
	err := e.work(ctx, id)
	if !queue.IsCancel(err) {
		t.Fatalf("Work() = %v, want a cancelled job", err)
	}
	if s := e.state(ctx, t, id); s.cursor != "c1" || s.cursorVersion != 0 {
		t.Fatalf("state = %+v", s)
	}
}

func TestUnreadableParamsCancelThePoll(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	if _, err := e.pool.Exec(ctx, `UPDATE hooks SET params = '[1]' WHERE id = $1`, id.String()); err != nil {
		t.Fatal(err)
	}
	if err := e.work(ctx, id); !queue.IsCancel(err) {
		t.Fatalf("Work() = %v, want the job cancelled", err)
	}
	if polls := e.connector.Polls(); len(polls) != 0 {
		t.Fatalf("connector was called: %+v", polls)
	}
}

func TestRefusedEventsKeepTheCursor(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	id := e.addHook(ctx, t, []byte("c1"))
	before := e.state(ctx, t, id)
	// PostgreSQL refuses U+0000 in JSON, after the cursor was advanced.
	bad := []ingest.Event{{ExternalID: "1", OccurredAt: now, Outputs: map[string]any{"title": "\x00"}}}
	e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
		return remote.PollResult{Events: bad, NextCursor: []byte("c2")}, nil
	}
	if err := e.work(ctx, id); err == nil || !strings.Contains(err.Error(), "ingest: insert event") {
		t.Fatalf("Work() = %v, want the insert of the event refused", err)
	}
	if after := e.state(ctx, t, id); after != before {
		t.Fatalf("state changed: %+v -> %+v", before, after)
	}
}

// failing is a database that refuses one step of the transaction of a poll.
type failing struct {
	*pgxpool.Pool
	begin, advance, commit error
}

func (f failing) Begin(ctx context.Context) (pgx.Tx, error) {
	if f.begin != nil {
		return nil, f.begin
	}
	tx, err := f.Pool.Begin(ctx)
	return failingTx{Tx: tx, advance: f.advance, commit: f.commit}, err
}

type failingTx struct {
	pgx.Tx
	advance, commit error
}

func (t failingTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if t.advance != nil {
		return failedRow{t.advance}
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

func (t failingTx) Commit(ctx context.Context) error {
	if t.commit != nil {
		return t.commit
	}
	return t.Tx.Commit(ctx)
}

type failedRow struct{ err error }

func (r failedRow) Scan(...any) error { return r.err }

func TestFailedTransactionKeepsTheCursor(t *testing.T) {
	boom := errors.New("boom")
	for name, database := range map[string]failing{
		"begin":   {begin: boom},
		"advance": {advance: boom},
		"commit":  {commit: boom},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			id := e.addHook(ctx, t, []byte("c1"))
			before := e.state(ctx, t, id)
			e.connector.PollFunc = func(remote.PollRequest) (remote.PollResult, error) {
				return remote.PollResult{NextCursor: []byte("c2")}, nil
			}
			database.Pool = e.pool
			worker := poll.New(database, e.connector, ingest.New(e.pool, nil), clock.NewFake(now), slog.New(slog.DiscardHandler), 1)
			err := worker.Work(ctx, &queue.Job[jobs.PollArgs]{Args: jobs.PollArgs{HookID: id.String()}})
			if !errors.Is(err, boom) {
				t.Fatalf("Work() = %v, want %v", err, boom)
			}
			if after := e.state(ctx, t, id); after != before {
				t.Fatalf("state changed: %+v -> %+v", before, after)
			}
		})
	}
}
