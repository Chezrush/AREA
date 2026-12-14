package providers_test

import (
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
)

// connector refuses to start on an invalid manifest: this finds it first.
func TestEveryRegisteredManifestIsValid(t *testing.T) {
	if _, err := catalog.Build(providers.All()); err != nil {
		t.Fatal(err)
	}
}

// A component without handler would be shown to users and fail at run time.
func TestEveryDeclaredComponentHasAHandler(t *testing.T) {
	for _, module := range providers.All() {
		built, err := catalog.Build([]catalog.Module{module})
		if err != nil {
			t.Fatal(err)
		}
		p := built.GetProviders()[0]
		for _, a := range p.GetActions() {
			if module.Actions[a.GetId()] == nil {
				t.Errorf("%s: action %q has no handler", p.GetId(), a.GetId())
			}
		}
		for _, r := range p.GetReactions() {
			if module.Reactions[r.GetId()] == nil {
				t.Errorf("%s: reaction %q has no handler", p.GetId(), r.GetId())
			}
		}
		if len(module.Actions) != len(p.GetActions()) || len(module.Reactions) != len(p.GetReactions()) {
			t.Errorf("%s: a handler has no declaration in the manifest", p.GetId())
		}
	}
}
