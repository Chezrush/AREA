package portable

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

const (
	namePath     = "/name"
	settingsPath = "/params"
)

// Order is what a user says of the workflow to create.
type Order struct {
	// Values fills the settings: node id, then parameter.
	Values map[string]map[string]any
	// Name replaces the one of the source, unless empty.
	Name    string
	Enabled bool
	// Key is the idempotency key, if any.
	Key string
}

// Preview is what a creation would make, and what it still needs.
type Preview struct {
	Name, Description string
	Services          []Requirement
	Settings          []Setting
}

// Setting is a parameter that the user fills in.
type Setting struct {
	NodeID, Param string
	Label         Text
	Required      bool
}

// Requirement is a service that a workflow uses.
type Requirement struct {
	ServiceID string
	State     State
	// AccountLabel names the connected account, empty when it has no name.
	AccountLabel string
	// node is the position of the first node that uses the service.
	node int
}

// State is what the user has of a service.
type State int

// The states of a service. Only the first two prevent a creation.
const (
	StateMissing State = iota
	StateNeedsReauth
	StateConnected
	// StateNotNeeded is for a service without accounts.
	StateNotNeeded
)

// source is a workflow to create, read from a file or from a template.
type source struct {
	name, description string
	graph             graph
	settings          []setting
	// path is where the request holds the source, for the errors. It is empty for a
	// template, which the request only names.
	path string
	// missing is the error of a service that the user has not connected.
	missing apperr.Code
}

// create makes the workflow through a save, once every rule is met. A refusal creates
// nothing. When engine cannot be told, the workflow stays saved, as for any creation.
func (s *Service) create(ctx context.Context, userID uuid.UUID, from source, order Order) (app.Workflow, error) {
	draft, err := from.draft(order)
	if err != nil {
		return app.Workflow{}, err
	}
	// Before the checks: a service disconnected since must not refuse a replay.
	replayed, err := s.workflows.Created(ctx, userID, order.Key)
	if err != nil {
		return app.Workflow{}, err
	}
	if !replayed {
		checked, err := s.check(ctx, from, order, draft)
		if err != nil {
			return app.Workflow{}, err
		}
		if err := refusal(append(checked.broken, checked.empty...)); err != nil {
			return app.Workflow{}, err
		}
		needs, err := s.requirements(ctx, checked.catalogue, from.graph)
		if err != nil {
			return app.Workflow{}, err
		}
		if err := from.refuseMissing(needs); err != nil {
			return app.Workflow{}, err
		}
	}
	w, err := s.workflows.Create(ctx, userID, draft, order.Key)
	if invalid, ok := errors.AsType[*app.InvalidGraphError](err); ok {
		// The catalogue changed since the check.
		return w, refusal(from.located(invalid.Violations, order))
	}
	return w, err
}

// preview tells what create would need. An empty setting and a service that is not
// connected are part of the answer; any other broken rule is an error.
func (s *Service) preview(ctx context.Context, from source, order Order) (Preview, error) {
	draft, err := from.draft(order)
	if err != nil {
		return Preview{}, err
	}
	checked, err := s.check(ctx, from, order, draft)
	if err != nil {
		return Preview{}, err
	}
	if err := refusal(checked.broken); err != nil {
		return Preview{}, err
	}
	needs, err := s.requirements(ctx, checked.catalogue, from.graph)
	if err != nil {
		return Preview{}, err
	}
	return Preview{Name: draft.Name, Description: draft.Description, Services: needs, Settings: from.described(checked.catalogue)}, nil
}

// checked is the result of the rules of a save.
type checked struct {
	catalogue Catalogue
	// empty holds the required settings without a value, broken the other rules.
	broken, empty []*workflowv1.Violation
}

func (s *Service) check(ctx context.Context, from source, order Order, draft app.Draft) (checked, error) {
	catalogue, err := s.services.Catalogue(ctx)
	if err != nil {
		return checked{}, err
	}
	result := checked{catalogue: catalogue}
	err = s.workflows.Check(ctx, draft)
	invalid, ok := errors.AsType[*app.InvalidGraphError](err)
	if err != nil && !ok {
		return checked{}, err
	}
	if ok {
		for _, v := range from.located(invalid.Violations, order) {
			if v.GetCode() == string(apperr.ValidationRequired) && strings.HasPrefix(v.GetField(), settingsPath) {
				result.empty = append(result.empty, v)
			} else {
				result.broken = append(result.broken, v)
			}
		}
	}
	nodes := from.graph.byID()
	for i, setting := range from.settings {
		component := catalogue.component(nodes[setting.NodeID])
		if _, declared := component[setting.Param]; component != nil && !declared {
			result.broken = append(result.broken, &workflowv1.Violation{
				Field: from.at("/settings/" + strconv.Itoa(i)), NodeId: setting.NodeID,
				Code: string(apperr.WorkflowInvalidParam), Message: "The component has no such parameter.",
			})
		}
	}
	return result, nil
}

func refusal(violations []*workflowv1.Violation) error {
	if len(violations) == 0 {
		return nil
	}
	return &app.InvalidGraphError{Violations: violations[:min(len(violations), validation.MaxViolations)]}
}

// draft fills the settings with the values of the order. Only a setting can be
// filled: the rest of the source is not the user's to change here.
func (from source) draft(order Order) (app.Draft, error) {
	left := map[setting]bool{}
	for _, s := range from.settings {
		left[s] = true
	}
	var refused []*workflowv1.Violation
	for _, nodeID := range slices.Sorted(maps.Keys(order.Values)) {
		for _, param := range slices.Sorted(maps.Keys(order.Values[nodeID])) {
			if !left[setting{NodeID: nodeID, Param: param}] {
				refused = append(refused, &workflowv1.Violation{
					Field: settingPath(nodeID, param), Code: string(apperr.ValidationInvalid), Message: "This is not one of the settings to fill.",
				})
			}
		}
	}
	if err := refusal(refused); err != nil {
		return app.Draft{}, err
	}

	filled := graph{Nodes: slices.Clone(from.graph.Nodes), Edges: from.graph.Edges}
	for i, n := range filled.Nodes {
		values := maps.Clone(order.Values[n.ID])
		// An empty field of a form is a parameter left out.
		maps.DeleteFunc(values, func(_ string, value any) bool { return value == nil || value == "" })
		if len(values) > 0 {
			params := map[string]any{}
			maps.Copy(params, n.Params)
			maps.Copy(params, values)
			filled.Nodes[i].Params = params
		}
	}
	converted, err := filled.proto()
	if err != nil {
		return app.Draft{}, err
	}
	name := from.name
	if order.Name != "" {
		name = order.Name
	}
	return app.Draft{Name: name, Description: from.description, Enabled: &order.Enabled, Graph: converted}, nil
}

// located moves the violations of a save to where the request holds the values.
func (from source) located(violations []*workflowv1.Violation, order Order) []*workflowv1.Violation {
	moved := make([]*workflowv1.Violation, len(violations))
	for i, v := range violations {
		to := &workflowv1.Violation{Field: from.at(v.GetField()), Code: v.GetCode(), Message: v.GetMessage(), NodeId: v.GetNodeId()}
		s, isSetting := from.settingAt(v.GetField())
		switch {
		case isSetting:
			to.Field = settingPath(s.NodeID, s.Param)
			if value := order.Values[s.NodeID][s.Param]; value == nil || value == "" {
				to.Code, to.Message = string(apperr.ValidationRequired), "This setting is required."
			}
		case v.GetField() == namePath && order.Name != "":
			to.Field = namePath
		}
		moved[i] = to
	}
	return moved
}

// settingAt finds the setting that a pointer of a save names, if any. The number of
// nodes and of settings of a file is only bounded by its size, so it builds no index.
func (from source) settingAt(field string) (setting, bool) {
	position, param, isParam := strings.Cut(strings.TrimPrefix(field, "/graph/nodes/"), "/params/")
	i, err := strconv.Atoi(position)
	if !isParam || err != nil || i >= len(from.graph.Nodes) {
		return setting{}, false
	}
	found := setting{NodeID: from.graph.Nodes[i].ID, Param: unescaper.Replace(param)}
	return found, slices.Contains(from.settings, found)
}

// at is where the request holds a value of the source: the whole body when it does
// not hold it.
func (from source) at(field string) string {
	if from.path == "" {
		return ""
	}
	return from.path + field
}

// described gives the settings with their label, in the order of the source.
func (from source) described(catalogue Catalogue) []Setting {
	nodes := from.graph.byID()
	described := make([]Setting, len(from.settings))
	for i, s := range from.settings {
		param := catalogue.component(nodes[s.NodeID])[s.Param]
		described[i] = Setting{NodeID: s.NodeID, Param: s.Param, Label: param.Label, Required: param.Required}
	}
	return described
}

// requirements lists the services of a graph, in the order of its nodes, with what
// the user has of each.
func (s *Service) requirements(ctx context.Context, catalogue Catalogue, g graph) ([]Requirement, error) {
	accounts, err := s.services.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	var needs []Requirement
	seen := map[string]bool{}
	for i, n := range g.Nodes {
		if n.ServiceID == "" || seen[n.ServiceID] {
			continue
		}
		seen[n.ServiceID] = true
		need := Requirement{ServiceID: n.ServiceID, node: i}
		account, connected := accounts[n.ServiceID]
		switch {
		case !catalogue[n.ServiceID].NeedsAccount:
			need.State = StateNotNeeded
		case connected && account.NeedsReauth:
			need.State, need.AccountLabel = StateNeedsReauth, account.Label
		case connected:
			need.State, need.AccountLabel = StateConnected, account.Label
		}
		needs = append(needs, need)
	}
	return needs, nil
}

// refuseMissing names every service that the user has to connect first.
func (from source) refuseMissing(needs []Requirement) error {
	refused := apperr.New(from.missing, "Some services are not connected.")
	for _, need := range needs {
		field := apperr.Field{
			Pointer: from.at("/graph/nodes/" + strconv.Itoa(need.node) + "/serviceId"),
			NodeID:  from.graph.Nodes[need.node].ID, ServiceID: need.ServiceID,
		}
		switch need.State {
		case StateMissing:
			field.Code, field.Message = from.missing, fmt.Sprintf("The service %q is not connected.", need.ServiceID)
		case StateNeedsReauth:
			field.Code, field.Message = apperr.ConnectionNeedsReauth, fmt.Sprintf("The access to the service %q has expired.", need.ServiceID)
		case StateConnected, StateNotNeeded:
			continue
		}
		refused.Fields = append(refused.Fields, field)
	}
	if len(refused.Fields) == 0 {
		return nil
	}
	return refused
}

// A JSON Pointer escapes these two characters.
var (
	escaper   = strings.NewReplacer("~", "~0", "/", "~1")
	unescaper = strings.NewReplacer("~0", "~", "~1", "/")
)

func settingPath(nodeID, param string) string {
	return settingsPath + "/" + escaper.Replace(nodeID) + "/" + escaper.Replace(param)
}
