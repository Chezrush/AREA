package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// writeProblem écrit une erreur au format RFC 9457 (schéma Problem du contrat OpenAPI). Un detail
// vide est omis : pour une erreur 500, rien de la cause interne n'est renvoyé au client.
func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
	}
	if detail != "" {
		p.Detail = &detail
	}
	instance := r.URL.Path
	p.Instance = &instance
	if id := requestid.FromContext(r.Context()); id != "" {
		p.RequestId = &id
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}
