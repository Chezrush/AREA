package validation

import (
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// component is what an action and a reaction of the catalogue have in common.
type component interface {
	GetParamsSchema() *structpb.Struct
	GetOutputs() map[string]connectorv1.OutputType
}

type componentKey struct{ provider, id string }

// catalogue is the response of connector, indexed.
type catalogue struct {
	providers          map[string]bool
	actions, reactions map[componentKey]component
}

func indexCatalog(response *connectorv1.GetCatalogResponse) catalogue {
	c := catalogue{
		providers: map[string]bool{},
		actions:   map[componentKey]component{},
		reactions: map[componentKey]component{},
	}
	for _, provider := range response.GetProviders() {
		c.providers[provider.GetId()] = true
		for _, a := range provider.GetActions() {
			c.actions[componentKey{provider.GetId(), a.GetId()}] = a
		}
		for _, r := range provider.GetReactions() {
			c.reactions[componentKey{provider.GetId(), r.GetId()}] = r
		}
	}
	return c
}

// lookup finds the component of a node: an action for a trigger, a reaction for
// a reaction node.
func (c catalogue) lookup(node *workflowv1.Node) (component, bool) {
	components := c.reactions
	if node.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER {
		components = c.actions
	}
	found, ok := components[componentKey{node.GetProviderId(), node.GetComponentId()}]
	return found, ok
}
