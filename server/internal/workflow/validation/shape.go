package validation

import (
	"cmp"
	"slices"
	"strconv"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// arc is an edge seen from the node it leaves: its target and its position.
type arc struct{ to, edge int }

// slot is the place an edge takes on the node it leaves.
type slot struct {
	from   int
	branch workflowv1.Branch
}

// link is an edge told apart from its copies: its place and its target.
type link struct {
	slot
	to int
}

// checkEdges checks each edge and records those that join two known nodes.
func (c *checker) checkEdges() {
	taken := map[slot]bool{}
	linked := map[link]bool{}
	for k, edge := range c.edges {
		pointer := "/graph/edges/" + strconv.Itoa(k)
		from, knownFrom := c.index[edge.GetFrom()]
		to, knownTo := c.index[edge.GetTo()]
		if !knownFrom || !knownTo {
			c.reportDangling(pointer, endOrNone(from, knownFrom), endOrNone(to, knownTo))
			continue
		}
		c.out[from] = append(c.out[from], arc{to: to, edge: k})

		out := slot{from: from, branch: edge.GetBranch()}
		c.checkBranch(out, taken, pointer)
		taken[out] = true

		if to == c.trigger {
			c.report(apperr.WorkflowInvalidEdge, to, pointer+"/to", "Nothing comes before the trigger.")
		}
		// The same edge twice is already reported above: it is not a merge.
		if same := (link{slot: out, to: to}); !linked[same] {
			if c.hasParent[to] {
				c.report(apperr.WorkflowMerge, to, pointer, "Two edges lead to this node: branches never merge.")
			}
			linked[same] = true
		}
		c.hasParent[to] = true
	}
	for i, node := range c.nodes {
		if node.GetKind() == workflowv1.NodeKind_NODE_KIND_REVIEW && len(c.out[i]) == 0 {
			c.report(apperr.WorkflowInvalidEdge, i, nodePointer(i), "A node follows a review: an approval has something to run.")
		}
	}
}

// noNode stands for the end of an edge that the graph does not hold.
const noNode = -1

func endOrNone(node int, known bool) int {
	if !known {
		return noNode
	}
	return node
}

// reportDangling reports the ends of an edge that the graph does not hold. The
// node in cause is the other end, when the graph holds it.
func (c *checker) reportDangling(pointer string, from, to int) {
	if from == noNode {
		c.report(apperr.WorkflowInvalidEdge, to, pointer+"/from", "The edge starts at a node that is not in the graph.")
	}
	if to == noNode {
		c.report(apperr.WorkflowInvalidEdge, from, pointer+"/to", "The edge leads to a node that is not in the graph.")
	}
}

func (c *checker) checkBranch(out slot, taken map[slot]bool, pointer string) {
	switch {
	case !branchFits(c.nodes[out.from].GetKind(), out.branch):
		c.report(apperr.WorkflowInvalidEdge, out.from, pointer+"/branch", `"true" and "false" leave a condition, "next" leaves any other node.`)
	case taken[out]:
		c.report(apperr.WorkflowInvalidEdge, out.from, pointer, "Only one edge leaves a node on a branch: the chain is linear.")
	}
}

// branchFits accepts any branch from a node of an unknown kind, which is
// already reported.
func branchFits(kind workflowv1.NodeKind, branch workflowv1.Branch) bool {
	switch kind {
	case workflowv1.NodeKind_NODE_KIND_CONDITION:
		return branch == workflowv1.Branch_BRANCH_TRUE || branch == workflowv1.Branch_BRANCH_FALSE
	case workflowv1.NodeKind_NODE_KIND_TRIGGER, workflowv1.NodeKind_NODE_KIND_REACTION, workflowv1.NodeKind_NODE_KIND_REVIEW:
		return branch == workflowv1.Branch_BRANCH_NEXT
	default:
	}
	return true
}

// checkShape walks the graph to find cycles, nodes that the trigger does not
// reach and every condition after the first one.
func (c *checker) checkShape() {
	const (
		unvisited = iota
		onPath
		done
	)
	state := make([]int, len(c.nodes))
	clock := 0
	var visit func(int)
	visit = func(i int) {
		state[i] = onPath
		clock++
		c.enter[i] = clock
		for _, a := range c.out[i] {
			switch state[a.to] {
			case unvisited:
				visit(a.to)
			case onPath:
				c.report(apperr.WorkflowCycle, a.to, "/graph/edges/"+strconv.Itoa(a.edge), "The edge closes a cycle.")
			}
		}
		state[i] = done
		c.last[i] = clock
	}
	walk := func(i int) {
		if state[i] == unvisited {
			visit(i)
		}
	}

	if c.trigger >= 0 {
		walk(c.trigger)
		for i, node := range c.nodes {
			// An edge cannot name a duplicate or a second trigger: both are already reported.
			if state[i] == unvisited && c.index[node.GetId()] == i && node.GetKind() != workflowv1.NodeKind_NODE_KIND_TRIGGER {
				c.report(apperr.WorkflowUnreachableNode, i, nodePointer(i), "No path leads from the trigger to this node.")
			}
		}
	}
	// What is left is numbered too, from its first node, so that its references
	// are checked.
	for i := range c.nodes {
		if !c.hasParent[i] {
			walk(i)
		}
	}
	for i := range c.nodes {
		walk(i)
	}
	c.checkOneCondition()
}

// checkOneCondition names every condition but the one met first, so that a
// nested condition is the one reported, whatever the order of the nodes.
func (c *checker) checkOneCondition() {
	var conditions []int
	for i, node := range c.nodes {
		if node.GetKind() == workflowv1.NodeKind_NODE_KIND_CONDITION {
			conditions = append(conditions, i)
		}
	}
	slices.SortFunc(conditions, func(a, b int) int { return cmp.Compare(c.enter[a], c.enter[b]) })
	for n := 1; n < len(conditions); n++ {
		i := conditions[n]
		c.report(apperr.WorkflowSecondCondition, i, nodePointer(i), "A workflow has at most one condition.")
	}
}

// precedes reports whether node a always runs before node b.
func (c *checker) precedes(a, b int) bool {
	return c.enter[a] < c.enter[b] && c.enter[b] <= c.last[a]
}
