package text_test

import (
	"context"
	"maps"
	"strings"
	"testing"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/text"
)

var module = catalog.Module{
	Manifest:  text.Manifest,
	Reactions: map[string]catalog.Execute{"compose": text.Compose},
}

func TestComposePublishesItsText(t *testing.T) {
	for _, written := range []string{"Draft reply", "  two\nlines, é 🎵 ", "{{ trigger.title }}"} {
		outputs, err := text.Compose(context.Background(), catalog.Call{Params: map[string]any{"text": written}}, "run:node")
		if err != nil {
			t.Fatal(err)
		}
		if want := map[string]any{"value": written}; !maps.Equal(outputs, want) {
			t.Errorf("outputs: %v, want %v", outputs, want)
		}
	}
}

func TestTheCatalogueShowsAReadOnlyReactionWithoutAccount(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{module})
	if err != nil {
		t.Fatal(err)
	}
	provider := built.GetProviders()[0]
	if provider.GetId() != "text" || provider.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_NONE || len(provider.GetActions()) != 0 {
		t.Errorf("provider: %v", provider)
	}
	compose := provider.GetReactions()[0]
	if compose.GetId() != "compose" || compose.GetEffect() != connectorv1.Effect_EFFECT_READ_ONLY {
		t.Errorf("reaction: %v", compose)
	}
	if want := map[string]connectorv1.OutputType{"value": connectorv1.OutputType_OUTPUT_TYPE_STRING}; !maps.Equal(compose.GetOutputs(), want) {
		t.Errorf("outputs: %v, want %v", compose.GetOutputs(), want)
	}
}

func TestTheTextIsRequiredAndBounded(t *testing.T) {
	registry, err := catalog.Registry([]catalog.Module{module})
	if err != nil {
		t.Fatal(err)
	}
	params := registry["text"].Reactions["compose"].Params
	tests := map[string]struct {
		values map[string]any
		valid  bool
	}{
		"missing":  {map[string]any{}, false},
		"empty":    {map[string]any{"text": ""}, false},
		"longest":  {map[string]any{"text": strings.Repeat("é", 10000)}, true},
		"too long": {map[string]any{"text": strings.Repeat("é", 10001)}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if fields := params.Check(tt.values); (fields == nil) != tt.valid {
				t.Errorf("problems: %v, want valid=%t", fields, tt.valid)
			}
		})
	}
}
