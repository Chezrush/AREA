package httpapi_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
)

// fakeShareImages answers the language it is asked for as the picture.
type fakeShareImages struct{}

func (fakeShareImages) Site(language string) shareimage.Image {
	return shareimage.Image{PNG: []byte("site " + language), Version: "5174"}
}

func TestDefaultShareImage(t *testing.T) {
	const year, hour = "public, max-age=31536000, immutable", "public, max-age=3600"
	handler, err := httpapi.NewHandler(newServer(fakeChecker{}, &fakeIdentity{}), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		query, known, caching, body string
		status                      int
	}{
		"no parameter":        {status: 200, caching: hour, body: "site "},
		"current version":     {query: "?lang=fr&v=5174", status: 200, caching: year, body: "site fr"},
		"former version":      {query: "?v=dead", status: 200, caching: hour, body: "site "},
		"picture unchanged":   {query: "?v=5174", known: `"5174"`, status: 304, caching: year},
		"picture has changed": {known: `"dead"`, status: 200, caching: hour, body: "site "},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/og/default.png"+c.query, http.NoBody)
			if c.known != "" {
				req.Header.Set("If-None-Match", c.known)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != c.status || res.Body.String() != c.body {
				t.Errorf("status %d, body %q, want %d, %q", res.Code, res.Body, c.status, c.body)
			}
			if got := res.Header().Get("Cache-Control"); got != c.caching {
				t.Errorf("Cache-Control %q, want %q", got, c.caching)
			}
			if got := res.Header().Get("ETag"); got != `"5174"` {
				t.Errorf("ETag %q", got)
			}
		})
	}
}
