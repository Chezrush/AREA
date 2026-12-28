package providers_test

import (
	"maps"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
)

// workflow applies these rules when a workflow is saved, and connector when a
// step runs.
func TestParameters(t *testing.T) {
	registry, err := catalog.Registry(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	type values = map[string]any
	for name, test := range map[string]struct {
		rules catalog.Params
		valid values
		// changes are valid ones, and refused are not, each on top of valid.
		changes, refused []values
	}{
		"github/new_commit": {
			rules:   registry["github"].Actions["new_commit"].Params,
			valid:   values{"repository": "octo/repo"},
			changes: []values{{"branch": "main"}, {"branch": "feat/12-été#1"}},
			refused: []values{{"branch": ""}, {"branch": "a b"}, {"branch": "a\n"}, {"branch": "a..b:c"}, {"branch": "a[1]"}, {"branch": `a\b`}},
		},
		"github/create_issue": {
			rules:   registry["github"].Reactions["create_issue"].Params,
			valid:   values{"repository": "octo/repo", "title": "Title"},
			changes: []values{{"body": ""}},
			refused: []values{{"title": ""}, {"title": " \n"}, {"repository": "octo/../x"}},
		},
		"github/add_label": {
			rules:   registry["github"].Reactions["add_label"].Params,
			valid:   values{"repository": "octo/repo", "issue_number": "12", "label": "good first issue"},
			refused: []values{{"label": ""}, {"label": " "}, {"issue_number": "#12"}, {"issue_number": "0"}, {"issue_number": float64(12)}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			check := func(change values, accepted bool) {
				t.Helper()
				params := maps.Clone(test.valid)
				maps.Copy(params, change)
				if fields := test.rules.Check(params); (len(fields) == 0) != accepted {
					t.Errorf("%q: %v", change, fields)
				}
			}
			for _, change := range append(test.changes, values{}) {
				check(change, true)
			}
			for _, change := range test.refused {
				check(change, false)
			}
		})
	}
}
