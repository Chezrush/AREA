package pgtest

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Together calls fn n times at once, on a pool to the database of pool whose n
// connections are open beforehand: opening one takes longer than most
// transactions, which would then run one after the other.
func Together(ctx context.Context, tb testing.TB, pool *pgxpool.Pool, n int, fn func(pool *pgxpool.Pool, i int)) {
	tb.Helper()
	config := pool.Config()
	config.MaxConns = int32(n) //nolint:gosec // G115: a few calls
	wide, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		tb.Fatalf("pgtest: %v", err)
	}
	defer wide.Close()
	open := make([]*pgxpool.Conn, n)
	for i := range open {
		if open[i], err = wide.Acquire(ctx); err != nil {
			tb.Fatalf("pgtest: %v", err)
		}
	}
	for _, conn := range open {
		conn.Release()
	}

	start := make(chan struct{})
	var all sync.WaitGroup
	for i := range n {
		all.Go(func() {
			<-start
			fn(wide, i)
		})
	}
	close(start)
	all.Wait()
}
