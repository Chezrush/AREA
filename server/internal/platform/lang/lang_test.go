package lang_test

import (
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

func TestNormalize(t *testing.T) {
	for tag, want := range map[string]string{"en": "en", "fr": "fr", "FR-ca": "fr", "de": "en", "": "en", "french": "en"} {
		if got := lang.Normalize(tag); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", tag, got, want)
		}
	}
}
