package migrations_test

import (
	"errors"
	"io/fs"
	"slices"
	"testing"

	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
)

func TestFSShowsTheMigrationsOfAuthkitAndOfTheQueue(t *testing.T) {
	files := migrations.FS()
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"20261213090000_identity_init.sql", "20261229120000_identity_events.sql", "20261229120001_river_v1.sql",
		"20261229190000_identity_factor_events.sql", "20261229220000_identity_passkey_events.sql",
	} {
		if !slices.Contains(names, name) {
			t.Errorf("%s is missing from %v", name, names)
		}
		if _, err := fs.ReadFile(files, name); err != nil {
			t.Error(err)
		}
	}
	if !slices.IsSorted(names) {
		t.Errorf("not sorted: %v", names)
	}
	if _, err := files.Open("missing.sql"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: %v", err)
	}
	if _, err := files.Open("."); !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("directory: %v", err)
	}
}
