package catalog_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const runnable = `
id: fake
manifest_version: 1
name: { en: Fake, fr: Factice }
category: dev
display: { mark: Fk, color: cassis }
auth: { type: none }
actions:
  - id: tick
    description: { en: Tick, fr: Tic }
    detection: poll
    interval: { default: 60s, min: 30s }
    params: { type: object }
reactions:
  - id: send
    description: { en: Send, fr: Envoyer }
    side_effect: false
    params:
      type: object
      required: [to]
      properties:
        to: { type: string, label: { en: To, fr: À }, format: email }
        name: { type: string, label: { en: Name, fr: Nom }, minLength: 2, maxLength: 3, pattern: "^a" }
        kind: { type: string, label: { en: Kind, fr: Type }, enum: [a, b] }
        count: { type: integer, label: { en: Count, fr: Nombre }, minimum: 1, maximum: 5 }
        ratio: { type: number, label: { en: Ratio, fr: Taux } }
        on: { type: boolean, label: { en: "On", fr: Actif } }
`

func poll(context.Context, catalog.Call, []byte) (catalog.Batch, error) { return catalog.Batch{}, nil }

func execute(context.Context, catalog.Call, string) (map[string]any, error) { return nil, nil }

func TestEveryComponentHasItsHandler(t *testing.T) {
	complete := catalog.Module{
		Manifest:  []byte(runnable),
		Actions:   map[string]catalog.Poll{"tick": poll},
		Reactions: map[string]catalog.Execute{"send": execute},
	}
	providers, err := catalog.Registry([]catalog.Module{complete})
	if err != nil || providers["fake"].OAuth || providers["fake"].Actions["tick"].Handler == nil || providers["fake"].Reactions["send"].Handler == nil {
		t.Fatalf("Registry() = %+v, %v", providers, err)
	}
	// A cursor is bound to the account, so a polled OAuth provider names it.
	oauth := complete
	oauth.Manifest = []byte(strings.Replace(runnable, "auth: { type: none }",
		"auth: { type: oauth2, authorize_url: https://fake.example/a, token_url: https://fake.example/t, client_id_env: A, client_secret_env: B }", 1))
	if _, err := catalog.Registry([]catalog.Module{oauth}); err == nil || !strings.Contains(err.Error(), "needs Account") {
		t.Errorf("Registry(no Account) = %v", err)
	}
	oauth.Account = func(context.Context, *http.Client, string) (catalog.Account, error) { return catalog.Account{}, nil }
	if _, err := catalog.Registry([]catalog.Module{oauth}); err != nil {
		t.Errorf("Registry(with Account) = %v", err)
	}
	for want, change := range map[string]func(*catalog.Module){
		`action "tick" has no handler`:   func(m *catalog.Module) { m.Actions = nil },
		`reaction "send" has no handler`: func(m *catalog.Module) { m.Reactions = map[string]catalog.Execute{"send": nil} },
		`action "tock" has no component`: func(m *catalog.Module) {
			m.Actions = map[string]catalog.Poll{"tick": poll, "tock": poll}
		},
		`reaction "drop" has no component`: func(m *catalog.Module) {
			m.Reactions = map[string]catalog.Execute{"send": execute, "drop": execute}
		},
	} {
		module := complete
		change(&module)
		if _, err := catalog.Registry([]catalog.Module{module}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Registry() = %v, want %q", err, want)
		}
	}
}

func TestParamsAreCheckedAgainstTheManifest(t *testing.T) {
	providers, err := catalog.Registry([]catalog.Module{{
		Manifest:  []byte(runnable),
		Actions:   map[string]catalog.Poll{"tick": poll},
		Reactions: map[string]catalog.Execute{"send": execute},
	}})
	if err != nil {
		t.Fatal(err)
	}
	params := providers["fake"].Reactions["send"].Params
	valid := map[string]any{"to": "a@b.c", "name": "ab", "kind": "b", "count": 5.0, "ratio": 0.5, "on": true}
	if fields := params.Check(valid); fields != nil {
		t.Errorf("valid values: %+v", fields)
	}
	for name, values := range map[string]map[string]any{
		"to":      {},
		"unknown": {"to": "a@b.c", "unknown": "x"},
	} {
		if fields := params.Check(values); len(fields) != 1 || fields[0].Pointer != "/params/"+name {
			t.Errorf("%s: %+v", name, fields)
		}
	}
	for name, values := range map[string][]any{
		"to":    {"nobody", "a\x00@b.c", 1.0, nil, []any{}},
		"name":  {"a", "abcd", "bb"},
		"kind":  {"c"},
		"count": {0.0, 6.0, 1.5, "2"},
		"ratio": {"1"},
		"on":    {"true", map[string]any{}},
	} {
		for _, value := range values {
			given := map[string]any{"to": "a@b.c"}
			given[name] = value
			fields := params.Check(given)
			if !slices.ContainsFunc(fields, func(f apperr.Field) bool { return f.Pointer == "/params/"+name }) || len(fields) != 1 {
				t.Errorf("%s = %v: %+v", name, value, fields)
			}
		}
	}
}
