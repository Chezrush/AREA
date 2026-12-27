package requestid_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

func TestMiddleware(t *testing.T) {
	tests := []struct {
		name     string
		incoming string
		keep     bool
	}{
		{"absent: generated", "", false},
		{"valid: kept", "abc-123_DEF.4", true},
		{"line break: replaced", "abc\r\nX-Injected: 1", false},
		{"too long: replaced", strings.Repeat("a", 129), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen string
			h := requestid.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				seen = requestid.FromContext(r.Context())
			}))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if tt.incoming != "" {
				req.Header.Set(requestid.Header, tt.incoming)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			got := rec.Header().Get(requestid.Header)
			if got == "" || got != seen {
				t.Fatalf("header %q, context %q: they must be equal and not empty", got, seen)
			}
			if (got == tt.incoming) != tt.keep {
				t.Fatalf("identifier %q for input %q (want kept: %v)", got, tt.incoming, tt.keep)
			}
		})
	}
}
