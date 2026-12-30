package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Option is one choice for a parameter.
type Option struct {
	// Value is what the parameter takes.
	Value string
	// Label is the name shown to the user.
	Label string
}

// OptionPage is one page of choices, in the order of the provider.
type OptionPage struct {
	Options []Option
	// Next names the next page; empty on the last one.
	Next string
}

// ListOptions returns one page of the choices of a source. parent is the value
// of the parameter that the source depends on, empty without one, and cursor
// the Next of the previous page. Both come from a client: a handler refuses what
// it cannot read with apperr.RequestInvalid, and never builds an address from it
// unchecked.
type ListOptions func(ctx context.Context, call Call, parent, cursor string) (OptionPage, error)

// OptionSource is a runnable source of choices.
type OptionSource struct {
	// NeedsParent says that the choices depend on another parameter.
	NeedsParent bool
	Handler     ListOptions
}

// sourcePattern is a provider id, then the name of a list of this provider.
var sourcePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}\.[a-z][a-z0-9_]{0,63}$`)

// optionSource declares a list of choices that the provider can give.
type optionSource struct {
	Source      string `yaml:"source"`
	NeedsParent bool   `yaml:"needs_parent"`
}

// paramOptions tells the clients where the choices of a parameter come from.
type paramOptions struct {
	Source string `yaml:"source" json:"source"`
	// DependsOn is the parameter whose value is the parent of the choices.
	DependsOn string `yaml:"dependsOn" json:"dependsOn,omitempty"`
}

func (m manifest) validateOptionSources() error {
	for i, declared := range m.OptionSources {
		same := func(other optionSource) bool { return other.Source == declared.Source }
		switch {
		case !sourcePattern.MatchString(declared.Source) || !strings.HasPrefix(declared.Source, m.ID+"."):
			return fmt.Errorf("option_sources: %q is not %s.<name>", declared.Source, m.ID)
		case slices.ContainsFunc(m.OptionSources[:i], same):
			return fmt.Errorf("option_sources: %q is declared twice", declared.Source)
		}
	}
	return nil
}

// validateOptions checks the parameters of a component that take their choices
// from a source of the provider.
func (m manifest) validateOptions(p *params) error {
	for name, property := range p.Properties {
		options := property.Options
		if options == nil {
			continue
		}
		i := slices.IndexFunc(m.OptionSources, func(s optionSource) bool { return s.Source == options.Source })
		if i < 0 {
			return fmt.Errorf("parameter %q: the source %q is not in option_sources", name, options.Source)
		}
		parent, declared := p.Properties[options.DependsOn]
		var err error
		switch {
		case property.Type != "string" || property.Enum != nil:
			err = errors.New("options are for strings without enum")
		case m.OptionSources[i].NeedsParent && (!declared || options.DependsOn == name || parent.Type != "string"):
			err = errors.New("dependsOn must name another string parameter: the source needs a parent")
		case !m.OptionSources[i].NeedsParent && options.DependsOn != "":
			err = errors.New("dependsOn is only for a source that needs a parent")
		}
		if err != nil {
			return fmt.Errorf("parameter %q: %w", name, err)
		}
	}
	return nil
}

// optionHandlers pairs every source of the manifest with its handler.
func (m manifest) optionHandlers(handlers map[string]ListOptions) (map[string]OptionSource, error) {
	sources := map[string]OptionSource{}
	for _, declared := range m.OptionSources {
		handler := handlers[declared.Source]
		if handler == nil {
			return nil, fmt.Errorf("the option source %q has no handler", declared.Source)
		}
		sources[declared.Source] = OptionSource{NeedsParent: declared.NeedsParent, Handler: handler}
	}
	for source := range handlers {
		if _, declared := sources[source]; !declared {
			return nil, fmt.Errorf("the handler of the option source %q is not in the manifest", source)
		}
	}
	return sources, nil
}
