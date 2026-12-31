// Package remote is what the engine needs from connector and workflow: small
// interfaces, their gRPC adapters, and which of their errors are worth a retry.
package remote

import (
	"context"
	"errors"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Connector reaches third parties.
type Connector interface { //nolint:iface // shared by the poll and step consumers, implemented here
	Poll(ctx context.Context, req PollRequest) (PollResult, error)
	Execute(ctx context.Context, req ExecuteRequest) (map[string]any, error)
}

// Workflows reads immutable workflow versions.
type Workflows interface { //nolint:iface // read by the step consumer, implemented here
	GetVersion(ctx context.Context, userID, versionID uuid.UUID) (Version, error)
}

// PollRequest asks for the occurrences of a trigger since Cursor.
type PollRequest struct {
	UserID       uuid.UUID
	ConnectionID uuid.UUID // zero: the user's connection to the provider
	ProviderID   string
	TriggerID    string
	Params       map[string]any
	Cursor       []byte // empty: first poll, answered with a baseline
}

// PollResult is one batch of occurrences.
type PollResult struct {
	Events     []ingest.Event
	NextCursor []byte
	HasMore    bool
}

// ExecuteRequest runs one reaction. Connector answers a repeated
// IdempotencyKey with the stored outputs.
type ExecuteRequest struct {
	UserID         uuid.UUID
	ConnectionID   uuid.UUID // zero: the user's connection to the provider
	ProviderID     string
	ReactionID     string
	Params         map[string]any
	IdempotencyKey string
}

// NodeKind is what a node does.
type NodeKind int

// Node kinds.
const (
	Trigger NodeKind = iota + 1
	Reaction
	Condition
	Review
)

// Operator is how a condition compares a value.
type Operator int

// Operators.
const (
	Equals Operator = iota + 1
	Contains
	GreaterThan
	LessThan
	Exists
	NotEquals
	IsEmpty
)

// Branch is which way an edge leaves its node.
type Branch int

// Branches.
const (
	Next Branch = iota + 1
	True
	False
)

// Test is the test of a condition node.
type Test struct {
	Value     string // one reference, such as {{ trigger.title }}
	Operator  Operator
	CompareTo *string // nil with Exists and IsEmpty
}

// Timeout is what happens to a review that nobody answered.
type Timeout string

// Timeouts, as ck_reviews_on_timeout lists them.
const (
	Expired  Timeout = "expired"
	Rejected Timeout = "rejected"
	Approved Timeout = "approved"
)

// ReviewSettings is what a review node waits for.
type ReviewSettings struct {
	Value     string // one reference, such as {{ node_2.value }}
	Delay     time.Duration
	OnTimeout Timeout
}

// Node is the trigger, a reaction, the condition or a review of a graph.
type Node struct {
	ID          string
	Kind        NodeKind
	ProviderID  string
	ComponentID string
	Params      map[string]any
	Test        *Test           // condition nodes only
	Review      *ReviewSettings // review nodes only
}

// Edge links a node to the one that follows it.
type Edge struct {
	From   string
	To     string
	Branch Branch
}

// Version is one immutable graph of a workflow.
type Version struct {
	ID         uuid.UUID
	WorkflowID uuid.UUID
	Number     int
	Nodes      []Node
	Edges      []Edge
}

// Transient reports whether retrying err can succeed, as the connector
// contract lists it, and the delay a rate-limited provider asked for.
func Transient(err error) (retry bool, after time.Duration) {
	var carrier interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &carrier) {
		return errors.Is(err, context.DeadlineExceeded), 0
	}
	st := carrier.GRPCStatus()
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Aborted:
		return true, 0
	case codes.ResourceExhausted:
		for _, d := range st.Details() {
			switch d := d.(type) {
			case *errdetails.ErrorInfo:
				retry = d.GetReason() == string(apperr.ProviderRateLimited)
			case *errdetails.RetryInfo:
				after = d.GetRetryDelay().AsDuration()
			}
		}
		if retry {
			return true, after
		}
	default: // every other code is final
	}
	return false, 0
}
