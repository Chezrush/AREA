package providers_test

import (
	"maps"
	"strings"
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
		"google/event_starting": {
			rules:   registry["google"].Actions["event_starting"].Params,
			valid:   values{},
			changes: []values{{"lead_minutes": float64(5)}, {"lead_minutes": float64(1440)}},
			refused: []values{{"lead_minutes": float64(4)}, {"lead_minutes": float64(1441)}, {"lead_minutes": 5.5}},
		},
		"google/new_file": {
			rules:   registry["google"].Actions["new_file"].Params,
			valid:   values{"folder": "1AbC_dEf-GhIjKlMnOpQrStUvWxYz01234"},
			changes: []values{{"folder": "root"}},
			refused: []values{{"folder": ""}, {"folder": "a' or 'b' in parents"}, {"folder": "https://drive.google.com/drive/folders/1AbC"}},
		},
		"google/send_email": {
			rules:   registry["google"].Reactions["send_email"].Params,
			valid:   values{"to": "ada@example.com", "subject": "Été", "body": "Hello\nAda"},
			changes: []values{{"to": " ada@example.com , o'neil+area@mail.example.org"}, {"to": strings.Repeat("a@b.fr,", 9) + "a@b.fr"}},
			refused: []values{
				{"subject": "Hello\nBcc: eve@example.com"},
				{"subject": "Hello\r"},
				{"subject": ""},
				{"body": ""},
				{"to": ""},
				{"to": "ada"},
				{"to": "ada@example.com\nBcc: eve@example.com"},
				{"to": "Ada <ada@example.com>"},
				{"to": strings.Repeat("a@b.fr,", 10) + "a@b.fr"},
			},
		},
		"google/append_row": {
			rules:   registry["google"].Reactions["append_row"].Params,
			valid:   values{"spreadsheet": "1AbC_dEf-GhIjKlMnOpQrStUvWxYz01234", "sheet": "Runs", "value_1": "=1+1"},
			changes: []values{{"value_1": ""}, {"value_8": "eight"}, {"interpret_values": true}, {"sheet": "Ada's: 2026/27"}},
			refused: []values{{"value_9": "nine"}, {"sheet": ""}, {"sheet": "a\nb"}, {"spreadsheet": "../../v4/x"}, {"interpret_values": "true"}, {"value_2": strings.Repeat("a", 20001)}},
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
