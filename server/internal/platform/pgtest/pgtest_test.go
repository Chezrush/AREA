package pgtest_test

import (
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

func TestEveryPoolHasItsOwnDatabase(t *testing.T) {
	first, second := pgtest.NewPool(t), pgtest.NewPool(t)
	if _, err := first.Exec(t.Context(), "CREATE TABLE only_here (id int)"); err != nil {
		t.Fatal(err)
	}
	var exists bool
	if err := second.QueryRow(t.Context(), "SELECT to_regclass('only_here') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("the two pools share a database")
	}
}
