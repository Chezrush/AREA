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
		{"absent : généré", "", false},
		{"valide : repris", "abc-123_DEF.4", true},
		{"retour à la ligne : remplacé", "abc\r\nX-Injected: 1", false},
		{"trop long : remplacé", strings.Repeat("a", 129), false},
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
				t.Fatalf("en-tête %q, contexte %q : doivent être égaux et non vides", got, seen)
			}
			if (got == tt.incoming) != tt.keep {
				t.Fatalf("identifiant %q pour l'entrée %q (repris attendu : %v)", got, tt.incoming, tt.keep)
			}
		})
	}
}
