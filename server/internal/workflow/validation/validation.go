// Package validation checks the graph of a workflow before it is saved.
//
// A graph is one trigger followed by a linear chain, with at most one condition
// whose two branches end the workflow without merging; an empty branch has no
// edge. A review waits for the user, anywhere before the last node. A graph holds at most MaxNodes nodes and MaxGraphBytes. Every component and
// parameter is checked against the catalogue of connector, and every
// `{{ ... }}` reference against the keys that an earlier node publishes.
// Nothing the user writes is evaluated.
package validation

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

// MaxViolations bounds the answer for one graph, like the 422 of gateway: a
// large graph must not give an answer too large to send.
const MaxViolations = 20

const (
	// MaxNodes bounds the steps of one run, trigger and condition included.
	MaxNodes = 100
	// MaxGraphBytes bounds the protobuf encoding of a graph, which each step loads.
	MaxGraphBytes = 256 << 10
	// maxReferences bounds the references of one value.
	maxReferences = 50
	// MinReviewMinutes is the shortest delay of a review.
	MinReviewMinutes = 1
	// MaxReviewMinutes is the longest one, 30 days.
	MaxReviewMinutes = 30 * 24 * 60
)

// nodeIDPattern is the NodeId of the API contract.
var nodeIDPattern = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// Catalog gives the services, actions and reactions that nodes may use. The
// gRPC client of connector is one.
type Catalog interface {
	GetCatalog(ctx context.Context, in *connectorv1.GetCatalogRequest, opts ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error)
}

// Validator checks graphs against the current catalogue.
type Validator struct {
	catalog Catalog
	timeout time.Duration
}

// New returns a validator that waits at most timeout for the catalogue.
func New(catalog Catalog, timeout time.Duration) *Validator {
	return &Validator{catalog: catalog, timeout: timeout}
}

// Validate returns the rules that graph breaks, in a stable order and at most
// MaxViolations of them; none when the graph is valid. It fails with
// server.unavailable when the catalogue cannot be read. A graph over the limits
// gets that violation alone.
func (v *Validator) Validate(ctx context.Context, graph *workflowv1.Graph) ([]*workflowv1.Violation, error) {
	if refused := overLimits(graph); refused != nil {
		return refused, nil
	}
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()
	response, err := v.catalog.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The service catalogue cannot be read.")
	}

	violations, _, err := Check(graph, response, nil)
	return violations, err
}

// Check is Validate with a catalogue already read. A required parameter without a
// value that isOpen accepts goes to empty: it does not count among the violations.
func Check(graph *workflowv1.Graph, from *connectorv1.GetCatalogResponse, isOpen func(nodeID, param string) bool) (violations, empty []*workflowv1.Violation, err error) {
	if refused := overLimits(graph); refused != nil {
		return refused, nil, nil
	}
	c := newChecker(graph, indexCatalog(from))
	c.isOpen = isOpen
	c.checkNodes()
	c.checkEdges()
	c.checkShape()
	if err := c.checkContents(); err != nil {
		return nil, nil, err
	}
	return c.violations, c.empty, nil
}

func overLimits(graph *workflowv1.Graph) []*workflowv1.Violation {
	if len(graph.GetNodes()) > MaxNodes {
		return tooLong("/graph/nodes", "A workflow has at most 100 nodes.")
	}
	if proto.Size(graph) > MaxGraphBytes {
		return tooLong("/graph", "A graph is at most 256 KiB.")
	}
	return nil
}

func tooLong(pointer, message string) []*workflowv1.Violation {
	return []*workflowv1.Violation{{Field: pointer, Code: string(apperr.ValidationTooLong), Message: message}}
}

// checker holds the state of one validation. Nodes are known by their position.
type checker struct {
	nodes     []*workflowv1.Node
	edges     []*workflowv1.Edge
	catalogue catalogue
	// schemas keeps each params schema read: many nodes share a component.
	schemas map[component]schema
	// index gives the first node that has an id.
	index map[string]int
	// trigger is the first node of that kind, -1 when there is none.
	trigger int
	// out lists the edges that leave a node and join two known nodes.
	out       [][]arc
	hasParent []bool
	// enter and last number the nodes in the order of a depth-first walk:
	// those below a node are numbered from enter+1 to last.
	enter, last []int
	violations  []*workflowv1.Violation
	// isOpen tells which required parameters go to empty; nil: none.
	isOpen func(nodeID, param string) bool
	empty  []*workflowv1.Violation
}

func newChecker(graph *workflowv1.Graph, cat catalogue) *checker {
	nodes := graph.GetNodes()
	c := &checker{
		nodes:     nodes,
		edges:     graph.GetEdges(),
		catalogue: cat,
		schemas:   map[component]schema{},
		index:     make(map[string]int, len(nodes)),
		trigger:   -1,
		out:       make([][]arc, len(nodes)),
		hasParent: make([]bool, len(nodes)),
		enter:     make([]int, len(nodes)),
		last:      make([]int, len(nodes)),
	}
	for i, node := range nodes {
		if _, taken := c.index[node.GetId()]; !taken {
			c.index[node.GetId()] = i
		}
		if c.trigger < 0 && node.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER {
			c.trigger = i
		}
	}
	return c
}

// report records a rule broken at pointer. node is the node in cause, or -1;
// its id is given only when the API contract accepts it.
func (c *checker) report(code apperr.Code, node int, pointer, message string) {
	if len(c.violations) < MaxViolations {
		c.violations = append(c.violations, c.violation(code, node, pointer, message))
	}
}

func (c *checker) violation(code apperr.Code, node int, pointer, message string) *workflowv1.Violation {
	v := &workflowv1.Violation{Field: pointer, Code: string(code), Message: message}
	if node >= 0 && nodeIDPattern.MatchString(c.nodes[node].GetId()) {
		v.NodeId = c.nodes[node].GetId()
	}
	return v
}

var pointerEscaper = strings.NewReplacer("~", "~0", "/", "~1")

// nodePointer is the JSON Pointer of a value of the node at position i, in the
// HTTP body.
func nodePointer(i int, path ...string) string {
	var pointer strings.Builder
	pointer.WriteString("/graph/nodes/" + strconv.Itoa(i))
	for _, segment := range path {
		pointer.WriteString("/" + pointerEscaper.Replace(segment))
	}
	return pointer.String()
}

// checkNodes checks the identity and the shape of every node, and how many of
// each kind the graph holds.
func (c *checker) checkNodes() {
	reactions := 0
	for i, node := range c.nodes {
		c.checkID(i, node)
		switch node.GetKind() {
		case workflowv1.NodeKind_NODE_KIND_TRIGGER, workflowv1.NodeKind_NODE_KIND_REACTION:
			if node.GetKind() == workflowv1.NodeKind_NODE_KIND_REACTION {
				reactions++
			} else if i != c.trigger {
				c.report(apperr.WorkflowSecondTrigger, i, nodePointer(i), "A workflow has exactly one trigger.")
			}
		case workflowv1.NodeKind_NODE_KIND_CONDITION, workflowv1.NodeKind_NODE_KIND_REVIEW:
			c.checkNoComponent(i, node)
		default:
			c.report(apperr.ValidationInvalid, i, nodePointer(i, "kind"), "A node is a trigger, a reaction, a condition or a review.")
			continue
		}
		if node.GetCondition() != nil && node.GetKind() != workflowv1.NodeKind_NODE_KIND_CONDITION {
			c.report(apperr.ValidationInvalid, i, nodePointer(i, "condition"), "Only a condition node has a condition.")
		}
		if node.GetReview() != nil && node.GetKind() != workflowv1.NodeKind_NODE_KIND_REVIEW {
			c.report(apperr.ValidationInvalid, i, nodePointer(i, "review"), "Only a review node has a review.")
		}
	}
	if c.trigger < 0 {
		c.report(apperr.WorkflowNoTrigger, -1, "/graph/nodes", "The graph has no trigger.")
	}
	if reactions == 0 {
		c.report(apperr.ValidationRequired, -1, "/graph/nodes", "A workflow needs at least one reaction.")
	}
}

func (c *checker) checkID(i int, node *workflowv1.Node) {
	id := node.GetId()
	isTrigger := node.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER
	switch {
	case !nodeIDPattern.MatchString(id):
		c.report(apperr.ValidationFormat, i, nodePointer(i, "id"), "A node id is 1 to 32 lowercase letters, digits or underscores.")
	case c.index[id] != i:
		c.report(apperr.WorkflowInvalidNodeID, i, nodePointer(i, "id"), "Another node has the same id.")
	case i == c.trigger && id != template.TriggerNode, !isTrigger && id == template.TriggerNode:
		c.report(apperr.WorkflowInvalidNodeID, i, nodePointer(i, "id"), `"trigger" is the id of the trigger node and of no other.`)
	}
}

func (c *checker) checkNoComponent(i int, node *workflowv1.Node) {
	const message = "A condition and a review have no component and no parameter."
	if node.GetProviderId() != "" {
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "serviceId"), message)
	}
	if node.GetComponentId() != "" {
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "componentId"), message)
	}
	if len(node.GetParams().GetFields()) > 0 {
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "params"), message)
	}
}
