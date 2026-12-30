package catalog

import (
	"fmt"
	"maps"
	"slices"
)

// Component is what connector needs to run one action or one reaction.
type Component[H Poll | Execute] struct {
	// Params checks the parameters against the manifest.
	Params Params
	// Outputs are the published keys that the manifest declares, with their type.
	Outputs map[string]string
	Handler H
}

// Provider is the runnable part of one provider.
type Provider struct {
	// OAuth says that the handlers need a connection of the user.
	OAuth     bool
	Actions   map[string]Component[Poll]
	Reactions map[string]Component[Execute]
	// Options are the sources of choices, by their full name.
	Options map[string]OptionSource
}

// Registry pairs every component of the manifests with its handler, by provider
// id. A component without handler and a handler without component are errors:
// the catalogue never offers what cannot run. So is an OAuth provider with
// actions and no Account: a new authorization keeps the connection, so only the
// account tells that the cursor of a hook belongs to another one.
func Registry(modules []Module) (map[string]Provider, error) {
	providers := map[string]Provider{}
	for i, module := range modules {
		m, err := parse(module.Manifest)
		if err != nil {
			return nil, fmt.Errorf("provider %d %q: %w", i, m.ID, err)
		}
		if m.Auth.Type == "oauth2" && len(m.Actions) > 0 && module.Account == nil {
			return nil, fmt.Errorf("provider %q: an OAuth provider with actions needs Account", m.ID)
		}
		p := Provider{
			OAuth:     m.Auth.Type == "oauth2",
			Actions:   map[string]Component[Poll]{},
			Reactions: map[string]Component[Execute]{},
		}
		for _, a := range m.Actions {
			if module.Actions[a.ID] == nil {
				return nil, fmt.Errorf("provider %q: action %q has no handler", m.ID, a.ID)
			}
			p.Actions[a.ID] = Component[Poll]{Params: a.Params.compile(), Outputs: a.Outputs, Handler: module.Actions[a.ID]}
		}
		for _, r := range m.Reactions {
			if module.Reactions[r.ID] == nil {
				return nil, fmt.Errorf("provider %q: reaction %q has no handler", m.ID, r.ID)
			}
			p.Reactions[r.ID] = Component[Execute]{Params: r.Params.compile(), Outputs: r.Outputs, Handler: module.Reactions[r.ID]}
		}
		for _, id := range slices.Sorted(maps.Keys(module.Actions)) {
			if _, declared := p.Actions[id]; !declared {
				return nil, fmt.Errorf("provider %q: the handler of the action %q has no component in the manifest", m.ID, id)
			}
		}
		for _, id := range slices.Sorted(maps.Keys(module.Reactions)) {
			if _, declared := p.Reactions[id]; !declared {
				return nil, fmt.Errorf("provider %q: the handler of the reaction %q has no component in the manifest", m.ID, id)
			}
		}
		if p.Options, err = m.optionHandlers(module.Options); err != nil {
			return nil, fmt.Errorf("provider %q: %w", m.ID, err)
		}
		providers[m.ID] = p
	}
	return providers, nil
}
