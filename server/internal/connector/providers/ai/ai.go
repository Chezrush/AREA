// Package ai is the AI provider: it gives a text to a model, with an instruction
// taken from a versioned prompt file (docs/en/providers/ai.md).
package ai

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

//go:embed manifest.yaml
var manifest []byte

const (
	// classifyPrompt is the only prompt_name of the manifest: with a single one,
	// every version that the catalogue offers exists.
	classifyPrompt = "sort_messages"
	// versionsMark is the enum of prompt_version in the embedded manifest.
	versionsMark = "[prompt_versions]"
	// deterministicImpl names Deterministic in the configuration.
	deterministicImpl = "deterministic"
)

// Load returns the provider, with the prompts of the folder dir and the model
// implementation named impl. Any unusable prompt file is an error.
func Load(dir, impl string) (catalog.Module, error) {
	var model Model
	switch impl {
	case deterministicImpl:
		model = Deterministic{}
	default:
		return catalog.Module{}, fmt.Errorf("unknown model implementation %q, expected %s", impl, deterministicImpl)
	}
	library, err := ReadLibrary(os.DirFS(dir))
	if err != nil {
		return catalog.Module{}, fmt.Errorf("prompts of %s: %w", dir, err)
	}
	return newModule(library, model)
}

func newModule(library Library, model Model) (catalog.Module, error) {
	versions := library.Versions(classifyPrompt)
	if len(versions) == 0 {
		return catalog.Module{}, fmt.Errorf("the prompt %q has no version", classifyPrompt)
	}
	return catalog.Module{
		Manifest:  bytes.Replace(manifest, []byte(versionsMark), []byte("["+strings.Join(versions, ", ")+"]"), 1),
		Reactions: map[string]catalog.Execute{"classify": classify(library, model)},
	}, nil
}

// classify publishes the category that the model gives to a text.
func classify(library Library, model Model) catalog.Execute {
	return func(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
		text, _ := call.Params["text"].(string)
		name, _ := call.Params["prompt_name"].(string)
		version, _ := call.Params["prompt_version"].(string)
		prompt, err := library.Prompt(name, version)
		if err != nil {
			return nil, apperr.Wrap(apperr.ProviderRejected, err, "The prompt version does not exist.")
		}
		answer, err := model.Complete(ctx, Request{Instruction: prompt.Text, Input: text})
		if err != nil {
			return nil, err
		}
		category := strings.TrimSpace(answer)
		if !slices.Contains(prompt.Categories, category) {
			return nil, apperr.Wrap(apperr.ProviderRejected, catalog.ErrUnreadable, "The model gave no category of the prompt.")
		}
		return map[string]any{"category": category}, nil
	}
}
