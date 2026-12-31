package portable

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// decode reads a file written by any AREA server. The version is read before the
// digest, and the digest before the content, so that the error says what is wrong
// with a file of another version or a damaged one.
func decode(content []byte) (document, error) {
	var head struct {
		Format string `json:"format"`
		// Any number is a version, 1.5 and 1e9 too.
		FormatVersion *float64 `json:"formatVersion"`
	}
	if err := json.Unmarshal(content, &head); err != nil || head.Format != formatName || head.FormatVersion == nil {
		return document{}, invalidFormat(err, "This is not a workflow file.")
	}
	if *head.FormatVersion != formatVersion {
		return document{}, apperr.New(apperr.ImportUnsupportedVersion,
			fmt.Sprintf("The file has version %v of the format; this server reads version %d.", *head.FormatVersion, formatVersion))
	}
	// Only now: another version may write its integrity in another way.
	var sealed struct {
		Integrity integrity `json:"integrity"`
	}
	if err := json.Unmarshal(content, &sealed); err != nil {
		return document{}, invalidFormat(err, "The file does not follow version 1 of the format.")
	}
	sum, err := digest(content)
	if err != nil {
		return document{}, invalidFormat(err, "This is not a workflow file.")
	}
	if sealed.Integrity.Algorithm != digestAlgorithm || sealed.Integrity.Digest != sum {
		return document{}, apperr.New(apperr.ImportIntegrityFailed, "The file is not the one that was exported: its digest does not match its content.")
	}
	var doc document
	if err := json.Unmarshal(content, &doc, json.RejectUnknownMembers(true)); err != nil {
		return document{}, invalidFormat(err, "The file does not follow version 1 of the format.")
	}
	return doc, checkSettings(doc.Graph, doc.Settings)
}

func invalidFormat(cause error, message string) error {
	return apperr.Wrap(apperr.ImportInvalidFormat, cause, message)
}

// checkSettings refuses a setting that no export writes: of a missing node, of a
// condition or of a review, given twice, or that has a value.
func checkSettings(g graph, settings []setting) error {
	nodes := g.byID()
	seen := map[setting]bool{}
	for i, s := range settings {
		n, exists := nodes[s.NodeID]
		if _, filled := n.Params[s.Param]; !exists || n.Kind == kindCondition || n.Kind == kindReview || filled || seen[s] {
			return invalidFormat(nil, fmt.Sprintf("The setting %d names a missing node, a condition, a review, or a parameter that already has a value or a setting.", i))
		}
		seen[s] = true
	}
	return nil
}

// proto gives the graph to the rules of a save. An unknown kind, operator, branch
// or timeout becomes the unspecified one, which they refuse with the node in cause.
func (g graph) proto() (*workflowv1.Graph, error) {
	converted := &workflowv1.Graph{}
	for _, n := range g.Nodes {
		to := &workflowv1.Node{
			Id: n.ID, ProviderId: n.ServiceID, ComponentId: n.ComponentID,
			Kind: workflowv1.NodeKind(enumValue(workflowv1.NodeKind_value, kindPrefix, n.Kind)),
		}
		if n.Params != nil {
			params, err := structpb.NewStruct(n.Params)
			if err != nil {
				return nil, invalidFormat(err, "The parameters of a node cannot be read.")
			}
			to.Params = params
		}
		if c := n.Condition; c != nil {
			to.Condition = &workflowv1.Condition{
				Value: c.Value, CompareTo: c.CompareTo,
				Operator: workflowv1.Operator(enumValue(workflowv1.Operator_value, operatorPrefix, c.Operator)),
			}
		}
		if r := n.Review; r != nil {
			to.Review = &workflowv1.ReviewSettings{
				Value: r.Value, DelayMinutes: r.DelayMinutes,
				OnTimeout: workflowv1.ReviewTimeout(enumValue(workflowv1.ReviewTimeout_value, timeoutPrefix, r.OnTimeout)),
			}
		}
		converted.Nodes = append(converted.Nodes, to)
	}
	for _, e := range g.Edges {
		converted.Edges = append(converted.Edges, &workflowv1.Edge{
			From: e.From, To: e.To, Branch: workflowv1.Branch(enumValue(workflowv1.Branch_value, branchPrefix, e.Branch)),
		})
	}
	return converted, nil
}

func (g graph) byID() map[string]node {
	nodes := make(map[string]node, len(g.Nodes))
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	return nodes
}

// enumValue is 0, the unspecified value, for a name that the format does not have. A
// file only holds lower case names.
func enumValue(values map[string]int32, prefix, name string) int32 {
	if name != strings.ToLower(name) {
		return 0
	}
	return values[prefix+strings.ToUpper(name)]
}
