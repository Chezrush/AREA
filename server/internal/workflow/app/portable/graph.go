package portable

import (
	"strings"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// The graph of a file has the fields and the values of the HTTP API.
type graph struct {
	Nodes []node `json:"nodes"`
	Edges []edge `json:"edges"`
}

type node struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	ServiceID   string         `json:"serviceId,omitzero"`
	ComponentID string         `json:"componentId,omitzero"`
	Params      map[string]any `json:"params,omitzero"`
	Condition   *condition     `json:"condition,omitzero"`
}

type condition struct {
	Value    string `json:"value"`
	Operator string `json:"operator"`
	// CompareTo is nil when the operator takes none: an empty text is a value.
	CompareTo *string `json:"compareTo,omitzero"`
}

type edge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Branch string `json:"branch"`
}

// Prefixes of the enumerations of the workflow contract: NODE_KIND_TRIGGER is
// "trigger" in a file.
const (
	kindPrefix     = "NODE_KIND_"
	operatorPrefix = "OPERATOR_"
	branchPrefix   = "BRANCH_"
)

// Kinds of the nodes that this package treats apart.
const (
	kindTrigger   = "trigger"
	kindCondition = "condition"
)

func enumName(value interface{ String() string }, prefix string) string {
	return strings.ToLower(strings.TrimPrefix(value.String(), prefix))
}

func graphOf(from *workflowv1.Graph) graph {
	g := graph{}
	for _, n := range from.GetNodes() {
		converted := node{
			ID: n.GetId(), Kind: enumName(n.GetKind(), kindPrefix),
			ServiceID: n.GetProviderId(), ComponentID: n.GetComponentId(),
		}
		if n.GetParams() != nil {
			converted.Params = n.GetParams().AsMap()
		}
		if c := n.GetCondition(); c != nil {
			converted.Condition = &condition{Value: c.GetValue(), Operator: enumName(c.GetOperator(), operatorPrefix), CompareTo: c.CompareTo}
		}
		g.Nodes = append(g.Nodes, converted)
	}
	for _, e := range from.GetEdges() {
		g.Edges = append(g.Edges, edge{From: e.GetFrom(), To: e.GetTo(), Branch: enumName(e.GetBranch(), branchPrefix)})
	}
	return g
}
