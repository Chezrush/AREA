package eventjobs_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage/postgres"

	"github.com/Chezrush/AREA/server/internal/identity/eventjobs"
	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

// mailer fails its first calls, then accepts.
type mailer struct {
	failures     int32
	calls, sends atomic.Int32
}

func (m *mailer) SendEvent(context.Context, string, string, events.Event) error {
	if m.calls.Add(1) <= m.failures {
		return errors.New("SMTP is down")
	}
	m.sends.Add(1)
	return nil
}

// newPool has the tables of identity, applied as the migrate command does.
func newPool(t *testing.T) (*pgxpool.Pool, uuid.UUID) {
	t.Helper()
	pool := pgtest.NewPool(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS())
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []func(context.Context) error{
		func(ctx context.Context) error { _, err := p.Up(ctx); return err },
		func(ctx context.Context) error { _, err := p.DownTo(ctx, 0); return err },
		func(ctx context.Context) error { _, err := p.Up(ctx); return err },
	} {
		if err := step(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	user := uuid.NewV7()
	if _, err := pool.Exec(t.Context(), `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ada@example.org', 'hash')`, user.String()); err != nil {
		t.Fatal(err)
	}
	return pool, user
}

func count(t *testing.T, pool *pgxpool.Pool, query string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// run works the jobs of pool until the test ends.
func run(t *testing.T, pool *pgxpool.Pool, m *mailer) *riverq.Queue {
	t.Helper()
	store := postgres.New(pool)
	workers := riverq.NewWorkers()
	riverq.AddWorker(workers, eventjobs.NewWorker(events.NewHandler(store, m, clock.System{}, time.Second), slog.New(slog.DiscardHandler)))
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 5}, workers)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- q.Run(ctx, 5*time.Second) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	return q
}

func factorReset(user uuid.UUID) events.Event {
	return events.Event{Kind: events.FactorReset, UserID: user, Key: "reset-1", OccurredAt: time.Now()}
}

func TestAFailedEmailIsRetriedAndSentOnce(t *testing.T) {
	pool, user := newPool(t)
	m := &mailer{failures: 1}
	q := run(t, pool, m)
	outbox := postgres.NewOutbox(eventjobs.NewQueue(q))

	for range 2 { // the same change, reported twice
		if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			return outbox.Emit(t.Context(), tx, factorReset(user))
		}); err != nil {
			t.Fatal(err)
		}
	}
	// River retries a first failure after about a second.
	deadline := time.Now().Add(30 * time.Second)
	for count(t, pool, `SELECT count(*) FROM river_job WHERE state = 'completed'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("not completed: %d calls", m.calls.Load())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if m.calls.Load() != 2 || m.sends.Load() != 1 {
		t.Fatalf("calls %d, sends %d, want 2 and 1", m.calls.Load(), m.sends.Load())
	}
	if n := count(t, pool, `SELECT count(*) FROM river_job`); n != 1 {
		t.Fatalf("jobs = %d, want 1", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM outbox_events WHERE handled_at IS NOT NULL`); n != 1 {
		t.Fatalf("handled events = %d, want 1", n)
	}
}

func TestARolledBackChangeEmitsNothing(t *testing.T) {
	pool, user := newPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 5}, nil)
	if err != nil {
		t.Fatal(err)
	}
	outbox := postgres.NewOutbox(eventjobs.NewQueue(q))

	failed := errors.New("the change fails")
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		if err := outbox.Emit(t.Context(), tx, factorReset(user)); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("err = %v", err)
	}
	for _, table := range []string{"outbox_events", "river_job"} {
		if n := count(t, pool, `SELECT count(*) FROM `+pgx.Identifier{table}.Sanitize()); n != 0 {
			t.Errorf("%s holds %d rows", table, n)
		}
	}
}

type failing struct{ err error }

func (f failing) Handle(context.Context, uuid.UUID) error { return f.err }

func TestFailuresAreLoggedTheLastOneAsAnError(t *testing.T) {
	boom := errors.New("SMTP is down")
	event := uuid.NewV7()
	for _, tt := range []struct {
		name    string
		err     error
		attempt int
		level   string
	}{
		{"success", nil, 1, ""},
		{"will be retried", boom, 4, `"level":"WARN"`},
		{"given up", boom, 5, `"level":"ERROR"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			worker := eventjobs.NewWorker(failing{tt.err}, slog.New(slog.NewJSONHandler(&logs, nil)))
			err := worker.Work(t.Context(), &queue.Job[eventjobs.Args]{Attempt: tt.attempt, MaxAttempts: 5, Args: eventjobs.Args{EventID: event}})
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}
			if tt.level == "" {
				if logs.Len() != 0 {
					t.Fatalf("logged %s", logs.String())
				}
				return
			}
			for _, want := range []string{tt.level, `"event_id":"` + event.String() + `"`, `"max_attempts":5`} {
				if !strings.Contains(logs.String(), want) {
					t.Errorf("%s missing from %s", want, logs.String())
				}
			}
		})
	}
}
