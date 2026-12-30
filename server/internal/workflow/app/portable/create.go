package portable

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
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

// request tells the order for this source apart from any other one with the same key.
func (o Order) request(source ...string) ([]byte, error) {
	content, err := json.Marshal(struct {
		Source  []string
		Values  map[string]map[string]any
		Name    string
		Enabled bool
	}{source, o.Values, o.Name, o.Enabled}, json.Deterministic(true))
	if err != nil {
		return nil, fmt.Errorf("digest the request: %w", err)
	}
	return content, nil
}

// Preview is what a creation would make, and what it still needs.
type Preview struct {
	Name, Description string
	Services          []Requirement
	Settings          []Setting
	// Filled are the personal parameters that the source fills itself: the user must
	// see where the workflow writes before they accept it.
	Filled []Filled
}

// Setting is a parameter that the user fills in.
type Setting struct {
	NodeID, Param string
	Label         Text
	Required      bool
}

// Filled is a personal parameter whose value is a reference to an earlier node.
type Filled struct {
	NodeID, Param string
	Label         Text
	Value         string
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
	// suggested are the values of the settings that the order does not name.
	suggested map[setting]string
	// path is where the request holds the source, for the errors. It is empty for a
	// template, which the request only names.
	path string
	// missing is the error of a service that the user has not connected.
	missing apperr.Code
}

// create makes the workflow through a save, once every rule is met. A refusal creates
// nothing. When engine cannot be told, the workflow stays saved, as for any creation.
// The source is only read when the key of the order has created nothing yet: it may
// have changed since.
func (s *Service) create(ctx context.Context, userID uuid.UUID, request []byte, order Order, sourceOf func() (source, error)) (app.Workflow, error) {
	return s.workflows.CreateOnce(ctx, userID, order.Key, request, func() (app.Draft, error) {
		from, err := sourceOf()
		if err != nil {
			return app.Draft{}, err
		}
		draft, err := from.draft(order)
		if err != nil {
			return app.Draft{}, err
		}
		known, err := s.services.Known(ctx)
		if err != nil {
			return app.Draft{}, err
		}
		draft.Catalogue = known.Source
		broken, empty, err := from.check(known.Catalogue, order, draft)
		if err != nil {
			return app.Draft{}, err
		}
		if err := app.Refusal(append(broken, empty...)); err != nil {
			return app.Draft{}, err
		}
		return draft, from.refuseMissing(from.requirements(known))
	})
}

// preview tells what create would need. An empty setting and a service that is not
// connected are part of the answer; any other broken rule is an error.
func (s *Service) preview(ctx context.Context, from source, order Order) (Preview, error) {
	draft, err := from.draft(order)
	if err != nil {
		return Preview{}, err
	}
	known, err := s.services.Known(ctx)
	if err != nil {
		return Preview{}, err
	}
	draft.Catalogue = known.Source
	broken, _, err := from.check(known.Catalogue, order, draft)
	if err != nil {
		return Preview{}, err
	}
	if err := app.Refusal(broken); err != nil {
		return Preview{}, err
	}
	preview := Preview{Name: draft.Name, Description: draft.Description, Services: from.requirements(known)}
	nodes := from.graph.byID()
	for _, s := range from.settings {
		if described, declared := s.describe(known.Catalogue, nodes); declared {
			preview.Settings = append(preview.Settings, described)
		}
	}
	for _, p := range from.personal(known.Catalogue) {
		// Any other value was refused.
		if value, isText := p.value.(string); isText {
			preview.Filled = append(preview.Filled, Filled{NodeID: from.graph.Nodes[p.node].ID, Param: p.name, Label: p.label, Value: value})
		}
	}
	return preview, nil
}

// check applies the rules of a save to the draft made from the source, then those of
// a text written by somebody else. empty holds the required settings without a value.
func (from source) check(catalogue Catalogue, order Order, draft app.Draft) (broken, empty []*workflowv1.Violation, err error) {
	broken, empty, err = app.CheckDraft(draft, func(nodeID, param string) bool {
		return slices.Contains(from.settings, setting{NodeID: nodeID, Param: param})
	})
	if err != nil {
		return nil, nil, err
	}
	broken, empty = from.located(broken, order), from.located(empty, order)
	if order.Name == "" && strings.ContainsFunc(from.name, misleads) {
		broken = append(broken, &workflowv1.Violation{
			Field: from.at(namePath), Code: string(apperr.ValidationInvalid), Message: "The name holds a control character or changes the direction of the text.",
		})
	}
	// A save refuses the control characters of a description.
	if strings.ContainsFunc(from.description, reverses) {
		broken = append(broken, &workflowv1.Violation{
			Field: from.at("/description"), Code: string(apperr.ValidationInvalid), Message: "The description changes the direction of the text.",
		})
	}
	for _, p := range from.personal(catalogue) {
		if !isReference(p.value) {
			broken = append(broken, &workflowv1.Violation{
				Field:  from.at("/graph/nodes/" + strconv.Itoa(p.node) + "/params/" + escaper.Replace(p.name)),
				NodeId: from.graph.Nodes[p.node].ID, Code: string(apperr.WorkflowInvalidParam),
				Message: "The value belongs to an account: an export leaves it out, for the user to fill in.",
			})
		}
	}
	return broken, empty, nil
}

// misleads tells whether a character can make a name look like another one.
func misleads(r rune) bool { return unicode.IsControl(r) || reverses(r) }

// reverses tells whether a character changes the direction of a text. The marks that a
// text in Arabic or in Hebrew needs do not: they are accepted.
func reverses(r rune) bool {
	return r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}

// personalParam is a personal parameter that the source fills itself.
type personalParam struct {
	node  int
	name  string
	label Text
	value any
}

func (from source) personal(catalogue Catalogue) []personalParam {
	var filled []personalParam
	for i, n := range from.graph.Nodes {
		component := catalogue.component(n)
		for _, name := range slices.Sorted(maps.Keys(component)) {
			if value, given := n.Params[name]; given && component[name].Personal {
				filled = append(filled, personalParam{node: i, name: name, label: component[name].Label, value: value})
			}
		}
	}
	return filled
}

// draft fills the settings with the values of the order, or else with the suggestions.
// Only a setting can be filled: the rest of the source is not the user's to change here.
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
	if err := app.Refusal(refused); err != nil {
		return app.Draft{}, err
	}

	filled := graph{Nodes: slices.Clone(from.graph.Nodes), Edges: from.graph.Edges}
	for i, n := range filled.Nodes {
		values := map[string]any{}
		for s, suggestion := range from.suggested {
			if s.NodeID == n.ID {
				values[s.Param] = suggestion
			}
		}
		maps.Copy(values, order.Values[n.ID])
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

// describe gives a setting with its label. One that left the catalogue is not declared:
// there is nothing to fill in any more.
func (s setting) describe(catalogue Catalogue, nodes map[string]node) (described Setting, declared bool) {
	param, declared := catalogue.component(nodes[s.NodeID])[s.Param]
	return Setting{NodeID: s.NodeID, Param: s.Param, Label: param.Label, Required: param.Required}, declared
}

// requirements lists the services of the graph, in the order of its nodes, with what
// the user has of each.
func (from source) requirements(known Known) []Requirement {
	var needs []Requirement
	seen := map[string]bool{}
	for i, n := range from.graph.Nodes {
		if n.ServiceID == "" || seen[n.ServiceID] {
			continue
		}
		seen[n.ServiceID] = true
		need := Requirement{ServiceID: n.ServiceID, node: i}
		account, connected := known.Accounts[n.ServiceID]
		switch {
		case !known.Catalogue[n.ServiceID].NeedsAccount:
			need.State = StateNotNeeded
		case connected && account.NeedsReauth:
			need.State, need.AccountLabel = StateNeedsReauth, account.Label
		case connected:
			need.State, need.AccountLabel = StateConnected, account.Label
		}
		needs = append(needs, need)
	}
	return needs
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
