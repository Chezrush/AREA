package catalog_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const withOptions = `
id: fake
manifest_version: 1
name: { en: Fake, fr: Factice }
category: dev
display: { mark: Fk, color: cassis }
auth: { type: none }
option_sources:
  - { source: fake.lists }
  - { source: fake.items, needs_parent: true }
reactions:
  - id: send
    description: { en: Send, fr: Envoyer }
    side_effect: false
    params:
      type: object
      properties:
        list: { type: string, label: { en: List, fr: Liste }, options: { source: fake.lists } }
        item: { type: string, label: { en: Item, fr: Élément }, options: { source: fake.items, dependsOn: list } }
        count: { type: integer, label: { en: Count, fr: Nombre } }
`

func TestOptionsOfAParameter(t *testing.T) {
	schema := mustBuild(t, withOptions).GetProviders()[0].GetReactions()[0].GetParamsSchema().AsMap()
	properties := schema["properties"].(map[string]any)
	list := properties["list"].(map[string]any)["options"].(map[string]any)
	if list["source"] != "fake.lists" || len(list) != 1 {
		t.Errorf("options of list: %v", list)
	}
	item := properties["item"].(map[string]any)["options"].(map[string]any)
	if item["source"] != "fake.items" || item["dependsOn"] != "list" {
		t.Errorf("options of item: %v", item)
	}
	if _, given := properties["count"].(map[string]any)["options"]; given {
		t.Error("a parameter without choices has options")
	}
}

func TestBuildRefusesWrongOptions(t *testing.T) {
	for name, tt := range map[string]struct{ from, to, want string }{
		"source of another provider": {"source: fake.lists }\n", "source: other.lists }\n", "is not fake.<name>"},
		"unreadable source":          {"source: fake.lists }\n", "source: fake.Lists }\n", "is not fake.<name>"},
		"source declared twice":      {"source: fake.items, needs", "source: fake.lists, needs", "declared twice"},
		"undeclared source":          {"options: { source: fake.lists }", "options: { source: fake.none }", "not in option_sources"},
		"not a string":               {"label: { en: Count, fr: Nombre }", "label: { en: Count, fr: Nombre }, options: { source: fake.lists }", "for strings"},
		"with an enum":               {"options: { source: fake.lists }", "enum: [a], options: { source: fake.lists }", "without enum"},
		"missing parent":             {", dependsOn: list", "", "needs a parent"},
		"unknown parent":             {"dependsOn: list", "dependsOn: other", "needs a parent"},
		"its own parent":             {"dependsOn: list", "dependsOn: item", "needs a parent"},
		"useless parent":             {"options: { source: fake.lists }", "options: { source: fake.lists, dependsOn: item }", "only for a source"},
	} {
		t.Run(name, func(t *testing.T) {
			broken := strings.Replace(withOptions, tt.from, tt.to, 1)
			if broken == withOptions {
				t.Fatalf("%q is not in the manifest", tt.from)
			}
			if _, err := catalog.Build([]catalog.Module{{Manifest: []byte(broken)}}); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Build() = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestEveryOptionSourceHasItsHandler(t *testing.T) {
	list := func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
		return catalog.OptionPage{}, nil
	}
	register := func(options map[string]catalog.ListOptions) (map[string]catalog.Provider, error) {
		return catalog.Registry([]catalog.Module{{
			Manifest: []byte(withOptions), Reactions: map[string]catalog.Execute{"send": execute}, Options: options,
		}})
	}
	providers, err := register(map[string]catalog.ListOptions{"fake.lists": list, "fake.items": list})
	if err != nil {
		t.Fatal(err)
	}
	if sources := providers["fake"].Options; len(sources) != 2 || sources["fake.lists"].NeedsParent || !sources["fake.items"].NeedsParent {
		t.Errorf("sources: %+v", sources)
	}
	if _, err := register(map[string]catalog.ListOptions{"fake.lists": list}); err == nil || !strings.Contains(err.Error(), `"fake.items" has no handler`) {
		t.Errorf("a source without handler: %v", err)
	}
	if _, err := register(map[string]catalog.ListOptions{"fake.lists": list, "fake.items": list, "fake.more": list}); err == nil ||
		!strings.Contains(err.Error(), `"fake.more" is not in the manifest`) {
		t.Errorf("a handler without source: %v", err)
	}
}
