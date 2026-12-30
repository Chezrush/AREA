package store_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/internal/workflow/store"
)

func TestListings(t *testing.T) {
	pool, _ := newStore(t)
	insert := func(slug string, published, featured bool) error {
		// The request of docs/en/server/official-templates.md.
		_, err := pool.Exec(t.Context(), "INSERT INTO template_listings (id, slug, published, featured) VALUES (uuidv7(), $1, $2, $3)",
			slug, published, featured)
		return err
	}
	if err := insert("a", false, true); err != nil {
		t.Fatal(err)
	}
	if err := insert("b", true, false); err != nil {
		t.Fatal(err)
	}
	if err := insert("a", true, true); pgCode(err) != "23505" {
		t.Errorf("second row of a template: %v", err)
	}
	got, err := store.New(pool).Listings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]portable.Listing{"a": {Featured: true}, "b": {Published: true}}, got); diff != "" {
		t.Errorf("listings (-want +got):\n%s", diff)
	}
}
