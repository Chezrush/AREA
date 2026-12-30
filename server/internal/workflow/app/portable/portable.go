package portable

import (
	"context"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
	"uuid"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/template"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

const (
	fileExtension = ".area.json"
	// maxFileName bounds the name before its extension, in characters.
	maxFileName = 60
)

// Workflows is what this package needs of the workflows of a user.
type Workflows interface {
	Get(ctx context.Context, userID, id uuid.UUID) (app.Workflow, error)
	CreateOnce(ctx context.Context, userID uuid.UUID, key string, request []byte, draftOf func() (app.Draft, error)) (app.Workflow, error)
}

// Services is what connector knows of the services.
type Services interface {
	Catalogue(ctx context.Context) (Catalogue, error)
	// Known reads the catalogue and the accounts of the user of the call at the same time.
	Known(ctx context.Context) (Known, error)
}

// Known is what one request reads from connector.
type Known struct {
	Catalogue Catalogue
	// Source is what Catalogue was read from, for the rules of a save.
	Source *connectorv1.GetCatalogResponse
	// Accounts holds the connected services of the user, by service id.
	Accounts map[string]Account
}

// Account is what a user connected to a service.
type Account struct {
	// Label names the third-party account, empty when it has no name.
	Label string
	// NeedsReauth is true when the service refuses its tokens.
	NeedsReauth bool
}

// Catalogue holds the services by id.
type Catalogue map[string]CatalogueService

// CatalogueService holds the components of a service by id.
type CatalogueService struct {
	// NeedsAccount is false for a service that anyone uses without connecting it.
	NeedsAccount       bool
	Actions, Reactions map[string]Component
}

// Component holds the parameters of an action or of a reaction by name.
type Component map[string]Param

// Param is what the catalogue says of a parameter.
type Param struct {
	// Personal is true for a value that is secret or belongs to an account.
	Personal bool
	Required bool
	Label    Text
}

// Text is a text in the languages of the product.
type Text struct {
	En string `json:"en"`
	Fr string `json:"fr"`
}

// component finds the component of a node. One that left the catalogue declares no
// parameter.
func (c Catalogue) component(n node) Component {
	components := c[n.ServiceID].Reactions
	if n.Kind == kindTrigger {
		components = c[n.ServiceID].Actions
	}
	return components[n.ComponentID]
}

// Service implements the use cases.
type Service struct {
	workflows Workflows
	services  Services
}

// New returns the use cases.
func New(workflows Workflows, services Services) *Service {
	return &Service{workflows: workflows, services: services}
}

// File is a workflow written as a file.
type File struct {
	Name    string
	Content []byte
}

// Export writes the current version of a workflow of the user, without the values
// that belong to an account.
func (s *Service) Export(ctx context.Context, userID, id uuid.UUID) (File, error) {
	w, err := s.workflows.Get(ctx, userID, id)
	if err != nil {
		return File{}, err
	}
	catalogue, err := s.services.Catalogue(ctx)
	if err != nil {
		return File{}, err
	}
	doc := document{Name: w.Name, Description: w.Description, Graph: graphOf(w.Graph)}
	for _, n := range doc.Graph.Nodes {
		component := catalogue.component(n)
		for _, name := range slices.Sorted(maps.Keys(n.Params)) {
			// Nothing tells what a parameter that left the catalogue holds.
			param, declared := component[name]
			if (!declared || param.Personal) && !isReference(n.Params[name]) {
				delete(n.Params, name)
				doc.Settings = append(doc.Settings, setting{NodeID: n.ID, Param: name})
			}
		}
	}
	content, err := encode(doc)
	if err != nil {
		return File{}, err
	}
	return File{Name: fileName(w.Name), Content: content}, nil
}

// isReference tells whether a value is one reference and nothing else, so that it
// names no account.
func isReference(value any) bool {
	text, isText := value.(string)
	if !isText {
		return false
	}
	refs, err := template.Refs(text)
	return err == nil && len(refs) == 1 && strings.HasPrefix(text, "{{") && strings.Index(text, "}}") == len(text)-len("}}")
}

// fileName keeps the letters and the digits of the name of a workflow, so that no
// system reads a path or a command in it.
func fileName(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	})
	base := strings.Join(words, "-")
	if utf8.RuneCountInString(base) > maxFileName {
		base = strings.TrimRight(string([]rune(base)[:maxFileName]), "-")
	}
	if base == "" {
		base = "workflow"
	}
	return base + fileExtension
}
