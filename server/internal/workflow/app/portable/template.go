package portable

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	templateExtension     = ".json"
	maxSlug               = 64
	maxTemplateName       = 100
	maxTemplateSummary    = 280
	maxTemplateDetail     = 2000
	maxTemplateOtherTexts = 1000
)

var (
	slugPattern     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	categoryPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	// colors are the color tokens of the clients.
	colors = []string{"mandarine", "curacao", "litchi", "pistache", "grenadine", "orgeat", "cassis"}
)

// official is a file of the official templates. Its graph is that of a workflow
// file, and its texts are in the languages of the product.
type official struct {
	slug string
	// Version is raised by each change of the file, and UpdatedAt is its day.
	Version     int               `json:"version"`
	UpdatedAt   string            `json:"updatedAt"`
	Category    string            `json:"category"`
	Color       string            `json:"color"`
	Featured    bool              `json:"featured"`
	Name        Text              `json:"name"`
	Summary     Text              `json:"summary"`
	Description Text              `json:"description"`
	Steps       map[string]Text   `json:"steps"` // title of each node
	Settings    []templateSetting `json:"settings"`
	Graph       graph             `json:"graph"`
}

type templateSetting struct {
	NodeID string `json:"nodeId"`
	Param  string `json:"param"`
	Label  Text   `json:"label"`
	// Suggestion is the value of a setting that the user leaves out.
	Suggestion Text `json:"suggestion,omitzero"`
	// Example shows the shape of a value that only the user knows. A setting has
	// either one.
	Example string `json:"example,omitzero"`
}

// readTemplates reads and checks every file, by slug. The components are not checked
// here: connector may be down when workflow starts. The tests of the repository
// check them with the real catalogue.
func readTemplates(files fs.FS) ([]official, error) {
	names, err := fs.Glob(files, "*"+templateExtension)
	if err != nil {
		return nil, fmt.Errorf("list the templates: %w", err)
	}
	templates := make([]official, len(names))
	for i, name := range names {
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read a template: %w", err)
		}
		t := &templates[i]
		if err := json.Unmarshal(content, t, json.RejectUnknownMembers(true)); err != nil {
			return nil, fmt.Errorf("read the template %s: %w", name, err)
		}
		t.slug = strings.TrimSuffix(name, templateExtension)
		if err := t.check(); err != nil {
			return nil, fmt.Errorf("check the template %s: %w", name, err)
		}
	}
	return templates, nil
}

func (t *official) check() error {
	_, dateErr := time.Parse(time.DateOnly, t.UpdatedAt)
	switch {
	case !slugPattern.MatchString(t.slug) || len(t.slug) > maxSlug:
		return errors.New("the name of the file is not a slug")
	case t.Version < 1:
		return errors.New("version starts at 1")
	case dateErr != nil:
		return fmt.Errorf("updatedAt: %w", dateErr)
	case !categoryPattern.MatchString(t.Category):
		return errors.New("category is not an identifier")
	case !slices.Contains(colors, t.Color):
		return fmt.Errorf("color is one of %v", colors)
	}
	texts := map[string]Text{}
	for _, n := range t.Graph.Nodes {
		texts["the step "+n.ID] = t.Steps[n.ID]
	}
	if len(t.Steps) != len(texts) {
		return errors.New("steps names the nodes of the graph, each once")
	}
	for _, s := range t.Settings {
		at := "the setting " + s.NodeID + "." + s.Param
		texts[at] = s.Label
		if (s.Suggestion == Text{}) == (s.Example == "") {
			return fmt.Errorf("%s has a suggestion or an example", at)
		}
		if s.Suggestion != (Text{}) {
			texts["the suggestion of "+at] = s.Suggestion
		}
	}
	for _, at := range slices.Sorted(maps.Keys(texts)) {
		if err := texts[at].check(maxTemplateOtherTexts); err != nil {
			return fmt.Errorf("%s: %w", at, err)
		}
	}
	if err := errors.Join(t.Name.check(maxTemplateName), t.Summary.check(maxTemplateSummary), t.Description.check(maxTemplateDetail)); err != nil {
		return fmt.Errorf("name, summary or description: %w", err)
	}
	return checkSettings(t.Graph, t.source(English).settings)
}

// check refuses a text that lacks a language or is longer than limit characters.
func (t Text) check(limit int) error {
	for _, text := range []string{t.En, t.Fr} {
		if text == "" || utf8.RuneCountInString(text) > limit {
			return fmt.Errorf("a text has 1 to %d characters in each language", limit)
		}
	}
	return nil
}

// The languages of a template.
const (
	English = "en"
	French  = "fr"
)

func (t Text) in(language string) string {
	if language == French {
		return t.Fr
	}
	return t.En
}

// source is the template as a workflow to create, with its texts in language.
func (t *official) source(language string) source {
	settings := make([]setting, len(t.Settings))
	suggested := map[setting]string{}
	for i, s := range t.Settings {
		settings[i] = setting{NodeID: s.NodeID, Param: s.Param}
		if s.Suggestion != (Text{}) {
			suggested[settings[i]] = s.Suggestion.in(language)
		}
	}
	return source{
		name: t.Name.in(language), description: t.Summary.in(language), graph: t.Graph, settings: settings, suggested: suggested,
		missing: apperr.StoreServiceMissing,
	}
}

// services gives the service of each node that has one, in order: the same service
// may come back.
func (t *official) services() []string {
	var chain []string
	for _, n := range t.Graph.Nodes {
		if n.ServiceID != "" {
			chain = append(chain, n.ServiceID)
		}
	}
	return chain
}
