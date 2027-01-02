package e2e

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/templates"
)

// A messenger has no session: it gets the picture of every official template all the same.
func TestEveryTemplateHasAShareImage(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	etag := func(path string) string {
		t.Helper()
		res := httptest.NewRecorder()
		s.api.ServeHTTP(res, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
		if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("%s: status %d, %s", path, res.Code, res.Header().Get("Content-Type"))
		}
		// WhatsApp is reported to drop pictures from 300 KB.
		if size := res.Body.Len(); size > 300_000 {
			t.Errorf("%s: %d bytes", path, size)
		}
		return res.Header().Get("ETag")
	}
	files, err := templates.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{etag("/og/default.png"): "the site", etag("/og/default.png?lang=fr"): "the site in French"}
	for _, file := range files {
		picture := "/og/templates/" + strings.TrimSuffix(file.Name(), ".json") + ".png"
		for _, path := range []string{picture, picture + "?lang=fr"} {
			got := etag(path)
			if same, taken := seen[got]; taken {
				t.Errorf("%s is the picture of %s", path, same)
			}
			seen[got] = path
		}
	}
	if got := etag("/og/templates/unknown.png"); seen[got] != "the site" {
		t.Errorf("an unknown template gets the picture of %q", seen[got])
	}
}
