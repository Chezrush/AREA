package store_test

import (
	"context"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/store"
)

func TestThePoolOutnumbersTheRefreshes(t *testing.T) {
	const url = "postgres://connector@localhost/area?pool_max_conns="
	for _, test := range []struct {
		configured string
		want       int32
	}{{"4", 12}, {"30", 30}} {
		pool, err := store.OpenPool(context.Background(), url+test.configured, 8)
		if err != nil {
			t.Fatal(err)
		}
		if got := pool.Config().MaxConns; got != test.want {
			t.Errorf("pool_max_conns=%s: %d connections, want %d", test.configured, got, test.want)
		}
		pool.Close()
	}
}
