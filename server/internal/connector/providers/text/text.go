// Package text is the Text provider: it composes a value for the next steps,
// without calling any third party (docs/en/providers/text.md).
package text

import (
	"context"
	_ "embed"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// Manifest declares the provider.
//
//go:embed manifest.yaml
var Manifest []byte

// Compose publishes the text of the step, whose references engine has already
// replaced.
func Compose(_ context.Context, call catalog.Call, _ string) (map[string]any, error) {
	return map[string]any{"value": call.Params["text"]}, nil
}
