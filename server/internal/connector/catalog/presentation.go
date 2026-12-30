package catalog

import (
	"fmt"
	"regexp"
	"slices"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

// markPattern keeps the mark within the drop that the clients draw.
var markPattern = regexp.MustCompile(`^[A-Z][a-z0-9]$`)

var (
	categories = []string{"dev", "streaming", "music", "organization", "communication"}
	// colors are the tones of packages/ui-tokens, and the enum of the API contract.
	colors = []string{"mandarine", "curacao", "litchi", "pistache", "grenadine", "orgeat", "cassis"}
)

// display is how the clients draw a provider without its logo.
type display struct {
	Mark  string `yaml:"mark"`
	Color string `yaml:"color"`
}

// permission says in words what a scope allows. A scope may need several.
type permission struct {
	Scope       string `yaml:"scope"`
	Description text   `yaml:"description"`
}

func (m manifest) validatePresentation() error {
	switch {
	case !slices.Contains(categories, m.Category):
		return fmt.Errorf("category %q is not one of %v", m.Category, categories)
	case !markPattern.MatchString(m.Display.Mark):
		return fmt.Errorf("display: mark %q does not match %s", m.Display.Mark, markPattern)
	case !slices.Contains(colors, m.Display.Color):
		return fmt.Errorf("display: color %q is not one of %v", m.Display.Color, colors)
	}
	worded := map[string]bool{}
	for _, p := range m.Permissions {
		if !slices.Contains(m.Auth.Scopes, p.Scope) {
			return fmt.Errorf("permissions: auth does not ask for the scope %q", p.Scope)
		}
		if !p.Description.complete() {
			return fmt.Errorf("permissions: the description of %q needs both en and fr", p.Scope)
		}
		worded[p.Scope] = true
	}
	for _, scope := range m.Auth.Scopes {
		if !worded[scope] {
			return fmt.Errorf("permissions: the scope %q has no description", scope)
		}
	}
	return nil
}

func (m manifest) permissionsProto() []*connectorv1.Permission {
	permissions := make([]*connectorv1.Permission, len(m.Permissions))
	for i, p := range m.Permissions {
		permissions[i] = &connectorv1.Permission{Scope: p.Scope, Description: p.Description.proto()}
	}
	return permissions
}
