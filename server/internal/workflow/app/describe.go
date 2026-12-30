package app

import (
	"context"
	"strings"
	"unicode/utf8"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	// MaxDescribed is how many versions one call describes: a page of runs.
	MaxDescribed = 100
	// MaxFound is how many workflows a search by name returns.
	MaxFound = 1000
)

// Description is a version without the parameters of its nodes.
type Description struct {
	VersionID, WorkflowID uuid.UUID
	WorkflowName          string
	Number                int32
	Nodes                 []*workflowv1.NodeDescription
}

// Descriptions reads what a list of runs shows of the workflows of a user.
type Descriptions interface {
	// Describe returns versions without the parameters of their nodes, and the
	// name of each workflow. It leaves out a version that the user does not have.
	Describe(ctx context.Context, userID uuid.UUID, versionIDs []uuid.UUID) ([]Version, map[uuid.UUID]string, error)
	// FindByName returns at most limit workflows whose name contains text.
	FindByName(ctx context.Context, userID uuid.UUID, text string, limit int) ([]uuid.UUID, error)
}

// Describe gives the versions of the user among versionIDs, with the current
// name of their workflow and their nodes in the order they run.
func (s *Service) Describe(ctx context.Context, userID uuid.UUID, versionIDs []uuid.UUID) ([]Description, error) {
	if len(versionIDs) > MaxDescribed {
		return nil, apperr.New(apperr.RequestInvalid, "At most 100 versions are described at once.")
	}
	versions, names, err := s.store.Describe(ctx, userID, versionIDs)
	if err != nil {
		return nil, storeError(err)
	}
	described := make([]Description, len(versions))
	for i, v := range versions {
		described[i] = Description{
			VersionID: v.ID, WorkflowID: v.WorkflowID, WorkflowName: names[v.WorkflowID],
			Number: v.Number, Nodes: inOrder(v.Graph),
		}
	}
	return described, nil
}

// FindByName returns the workflows of the user whose name contains text,
// whatever the case and the accents.
func (s *Service) FindByName(ctx context.Context, userID uuid.UUID, text string) ([]uuid.UUID, error) {
	// PostgreSQL stores no U+0000 in text.
	if text == "" || utf8.RuneCountInString(text) > maxNameLength || strings.ContainsRune(text, 0) {
		return nil, apperr.New(apperr.RequestInvalid, "The text to find has 1 to 100 characters, without a null one.")
	}
	found, err := s.store.FindByName(ctx, userID, text, MaxFound)
	if err != nil {
		return nil, storeError(err)
	}
	return found, nil
}

// inOrder follows the edges of graph from its trigger, the branch where the
// condition holds first.
func inOrder(graph *workflowv1.Graph) []*workflowv1.NodeDescription {
	nodes := make(map[string]*workflowv1.Node, len(graph.GetNodes()))
	start := ""
	for _, n := range graph.GetNodes() {
		nodes[n.GetId()] = n
		if n.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER {
			start = n.GetId()
		}
	}
	type exit struct {
		from   string
		branch workflowv1.Branch
	}
	next := make(map[exit]string, len(graph.GetEdges()))
	for _, e := range graph.GetEdges() {
		next[exit{e.GetFrom(), e.GetBranch()}] = e.GetTo()
	}

	var ordered []*workflowv1.NodeDescription
	follow := func(id string, branch workflowv1.Branch) (last string) {
		for {
			n, ok := nodes[id]
			if !ok {
				return last
			}
			// A node is met once, whatever the edges say.
			delete(nodes, id)
			ordered = append(ordered, &workflowv1.NodeDescription{
				Id: id, Kind: n.GetKind(), ProviderId: n.GetProviderId(), ComponentId: n.GetComponentId(), Branch: branch,
			})
			last, id = id, next[exit{id, workflowv1.Branch_BRANCH_NEXT}]
		}
	}
	condition := follow(start, workflowv1.Branch_BRANCH_UNSPECIFIED)
	for _, branch := range []workflowv1.Branch{workflowv1.Branch_BRANCH_TRUE, workflowv1.Branch_BRANCH_FALSE} {
		follow(next[exit{condition, branch}], branch)
	}
	return ordered
}
