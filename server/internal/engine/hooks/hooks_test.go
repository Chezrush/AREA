package hooks_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

type state struct {
	revision      int64
	versionID     string
	enabled       bool
	cursor        []byte
	cursorVersion int64
	pollSeconds   int64
	nextPollAt    time.Time
}

func load(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id uuid.UUID) state {
	t.Helper()
	var s state
	err := pool.QueryRow(ctx, `
SELECT revision, workflow_version_id::text, enabled, cursor, cursor_version,
       extract(epoch FROM poll_interval)::bigint, next_poll_at
FROM hooks WHERE id = $1`, id.String()).
		Scan(&s.revision, &s.versionID, &s.enabled, &s.cursor, &s.cursorVersion, &s.pollSeconds, &s.nextPollAt)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var (
	now   = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	later = now.Add(time.Minute)
	// soon is when a hook enabled or changed is polled: at once would let a toggled workflow force polls.
	soon = now.Add(30 * time.Second)
)

// setCursor does what a first poll does: a cursor, and the next poll one interval away.
func setCursor(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id uuid.UUID) {
	t.Helper()
	if _, err := pool.Exec(ctx, `UPDATE hooks SET cursor = 'c1', next_poll_at = $2 WHERE id = $1`, id.String(), later); err != nil {
		t.Fatal(err)
	}
}

func desired() hooks.Desired {
	return hooks.Desired{
		WorkflowID:        uuid.NewV7(),
		Revision:          1,
		UserID:            uuid.NewV7(),
		WorkflowVersionID: uuid.NewV7(),
		Enabled:           true,
		TriggerNodeID:     "trigger",
		ProviderID:        "github",
		TriggerID:         "new_issue",
		ConnectionID:      uuid.NewV7(),
		Params:            map[string]any{"repo": "a/b"},
	}
}

func TestSet(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	store := hooks.New(pool, clock.NewFake(now), time.Minute)
	d := desired()

	id, applied, err := store.Set(ctx, d)
	if err != nil || !applied {
		t.Fatalf("first Set() = %v, %v", applied, err)
	}
	s := load(ctx, t, pool, id)
	if s.revision != 1 || s.cursor != nil || s.pollSeconds != 60 || !s.nextPollAt.Equal(now) {
		t.Fatalf("created hook = %+v", s)
	}

	t.Run("replay and older revision change nothing", func(t *testing.T) {
		for _, rev := range []int64{1, 0} {
			old := d
			old.Revision = rev
			old.Enabled = false
			got, applied, err := store.Set(ctx, old)
			if err != nil || applied || got != id {
				t.Fatalf("Set(rev %d) = %v, %v, %v", rev, got, applied, err)
			}
		}
		if s := load(ctx, t, pool, id); s.revision != 1 || !s.enabled {
			t.Fatalf("hook changed: %+v", s)
		}
	})

	t.Run("new version keeps the cursor", func(t *testing.T) {
		setCursor(ctx, t, pool, id)
		d.Revision = 2
		d.WorkflowVersionID = uuid.NewV7()
		if _, applied, err := store.Set(ctx, d); err != nil || !applied {
			t.Fatalf("Set() = %v, %v", applied, err)
		}
		s := load(ctx, t, pool, id)
		if string(s.cursor) != "c1" || s.cursorVersion != 0 || s.versionID != d.WorkflowVersionID.String() || !s.nextPollAt.Equal(later) {
			t.Fatalf("hook = %+v", s)
		}
	})

	t.Run("disabling keeps the cursor, enabling again clears it and polls soon", func(t *testing.T) {
		d.Revision = 3
		d.Enabled = false
		if _, _, err := store.Set(ctx, d); err != nil {
			t.Fatal(err)
		}
		if s := load(ctx, t, pool, id); s.enabled || string(s.cursor) != "c1" || s.cursorVersion != 0 || !s.nextPollAt.Equal(later) {
			t.Fatalf("disabled hook = %+v", s)
		}
		d.Revision = 4
		d.Enabled = true
		if _, _, err := store.Set(ctx, d); err != nil {
			t.Fatal(err)
		}
		if s := load(ctx, t, pool, id); !s.enabled || s.cursor != nil || s.cursorVersion != 1 || !s.nextPollAt.Equal(soon) {
			t.Fatalf("enabled hook = %+v", s)
		}
	})

	t.Run("changing the trigger clears the cursor and polls soon", func(t *testing.T) {
		changes := []func(*hooks.Desired){
			func(d *hooks.Desired) { d.Params = map[string]any{"repo": "a/c"} },
			func(d *hooks.Desired) { d.TriggerID = "new_pr" },
			func(d *hooks.Desired) { d.ConnectionID = uuid.NewV7() },
			func(d *hooks.Desired) { d.ConnectionID = uuid.UUID{} },
		}
		for i, change := range changes {
			setCursor(ctx, t, pool, id)
			before := load(ctx, t, pool, id).cursorVersion
			d.Revision++
			change(&d)
			if _, _, err := store.Set(ctx, d); err != nil {
				t.Fatal(err)
			}
			if s := load(ctx, t, pool, id); s.cursor != nil || s.cursorVersion != before+1 || !s.nextPollAt.Equal(soon) {
				t.Fatalf("change %d: hook = %+v", i, s)
			}
		}
	})
}

func TestSetNeverChangesTheUserOfAHook(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	store := hooks.New(pool, clock.NewFake(now), time.Minute)
	d := desired()
	id, _, err := store.Set(ctx, d)
	if err != nil {
		t.Fatal(err)
	}

	other := d
	other.UserID = uuid.NewV7()
	other.Enabled = false
	for _, revision := range []int64{1, 2} {
		other.Revision = revision
		if got, applied, err := store.Set(ctx, other); !errors.Is(err, hooks.ErrNotFound) || applied || got != (uuid.UUID{}) {
			t.Fatalf("Set(revision %d) by another user = %v, %v, %v, want ErrNotFound", revision, got, applied, err)
		}
	}
	var user string
	if err := pool.QueryRow(ctx, `SELECT user_id::text FROM hooks WHERE id = $1`, id.String()).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if s := load(ctx, t, pool, id); user != d.UserID.String() || s.revision != 1 || !s.enabled {
		t.Fatalf("hook changed: user %s, %+v", user, s)
	}
}

func TestSetWithoutConnection(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	d := desired()
	d.ConnectionID = uuid.UUID{}

	id, _, err := hooks.New(pool, clock.System{}, time.Minute).Set(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	var isNull bool
	if err := pool.QueryRow(ctx, `SELECT connection_id IS NULL FROM hooks WHERE id = $1`, id.String()).Scan(&isNull); err != nil || !isNull {
		t.Fatalf("connection_id IS NULL = %v, %v", isNull, err)
	}
}

func TestSetConcurrentRevisions(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	store := hooks.New(pool, clock.System{}, time.Minute)
	d := desired()

	var wg sync.WaitGroup
	ids := make([]uuid.UUID, 20)
	for i := range ids {
		wg.Go(func() {
			r := d
			r.Revision = int64(20 - i)
			id, _, err := store.Set(ctx, r)
			if err != nil {
				t.Error(err)
			}
			ids[i] = id
		})
	}
	wg.Wait()

	for _, id := range ids[1:] {
		if id != ids[0] {
			t.Fatalf("ids differ: %v", ids)
		}
	}
	if s := load(ctx, t, pool, ids[0]); s.revision != 20 {
		t.Fatalf("revision = %d, want 20", s.revision)
	}
}

func TestSetFailsWhenTheDatabaseIsDown(t *testing.T) {
	pool := storetest.NewPool(t)
	store := hooks.New(pool, clock.System{}, time.Minute)
	pool.Close()
	if _, _, err := store.Set(context.Background(), desired()); err == nil {
		t.Fatal("Set() = nil, want an error")
	}
}

func TestSetRefusesParamsThatAreNotJSON(t *testing.T) {
	d := desired()
	d.Params = map[string]any{"f": func() {}}
	if _, _, err := hooks.New(nil, clock.System{}, time.Minute).Set(context.Background(), d); err == nil {
		t.Fatal("Set() = nil, want an error")
	}
}
