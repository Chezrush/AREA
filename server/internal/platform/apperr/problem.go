package apperr

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Problem is the Problem schema of the API contract (RFC 9457).
type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Code      Code   `json:"code"`
	Detail    string `json:"detail,omitempty"`
	Instance  string `json:"instance,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	// Errors has one entry per invalid value, or per service to connect.
	Errors []FieldError `json:"errors,omitempty"`
}

// FieldError is the FieldError schema of the API contract.
type FieldError struct {
	Field   string `json:"field"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
	// NodeID names the node of a workflow graph in cause.
	NodeID string `json:"nodeId,omitempty"`
	// ServiceID names the service that the user has to connect.
	ServiceID string `json:"serviceId,omitempty"`
}

// NewProblem describes err to a client. A 5xx carries no detail: nothing about
// its cause leaves the server. A code internal to the services is replaced.
func NewProblem(ctx context.Context, err error) Problem {
	e := From(err)
	code := e.Code.listed()
	public, internal := internalCodes[code]
	if internal {
		code = public
	}
	p := Problem{
		Type:      "about:blank",
		Title:     http.StatusText(code.HTTP()),
		Status:    code.HTTP(),
		Code:      code,
		RequestID: requestid.FromContext(ctx),
	}
	if !internal && p.Status < http.StatusInternalServerError {
		p.Detail = e.Message
		for _, f := range e.Fields {
			p.Errors = append(p.Errors, FieldError{Field: f.Pointer, Code: f.Code.listed(), Message: f.Message, NodeID: f.NodeID, ServiceID: f.ServiceID})
		}
	}
	return p
}

// WriteProblem answers the request with err as application/problem+json.
func WriteProblem(w http.ResponseWriter, r *http.Request, err error) {
	p := NewProblem(r.Context(), err)
	p.Instance = r.URL.Path
	if wait := From(err).RetryAfter; wait > 0 {
		// Whole seconds, rounded up: a client that waits this long is not refused again.
		w.Header().Set("Retry-After", strconv.FormatInt(int64((wait+time.Second-1)/time.Second), 10))
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p) //nolint:errchkjson // the status is sent: a failed write has no one left to tell
}
