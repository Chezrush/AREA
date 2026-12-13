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
