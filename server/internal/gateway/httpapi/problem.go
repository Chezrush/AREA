package httpapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// problemCodes gives the stable code of the errors the HTTP layer raises by itself.
var problemCodes = map[int]string{
	http.StatusBadRequest:          "request.invalid",
	http.StatusNotFound:            "request.not_found",
	http.StatusInternalServerError: "server.internal",
	http.StatusNotImplemented:      "server.not_implemented",
}

// newProblem builds a Problem of the contract. An empty detail is omitted: nothing about the
// internal cause of a 500 reaches the client.
func newProblem(ctx context.Context, status int, detail string) Problem {
	p := Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   problemCodes[status],
	}
	if detail != "" {
		p.Detail = &detail
	}
	if id := requestid.FromContext(ctx); id != "" {
		p.RequestId = &id
	}
	return p
}

// writeProblem writes an error as application/problem+json (RFC 9457).
func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := newProblem(r.Context(), status, detail)
	instance := r.URL.Path
	p.Instance = &instance
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}
