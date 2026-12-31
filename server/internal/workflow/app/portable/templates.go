package portable

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"unicode"
	"uuid"

	"golang.org/x/text/unicode/norm"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// Listing is what the team decided for a template since the release.
type Listing struct {
	Published, Featured bool
}

// Listings stores these decisions. A template without one is published, and
// featured when its file says so.
type Listings interface {
	Listings(ctx context.Context) (map[string]Listing, error)
}

// Templates is the official Store: the templates of the repository.
type Templates struct {
	service   *Service
	listings  Listings
	templates []official
}

// NewTemplates reads the templates of files, and refuses a malformed one.
func NewTemplates(files fs.FS, service *Service, listings Listings) (*Templates, error) {
	templates, err := readTemplates(files)
	if err != nil {
		return nil, err
	}
	return &Templates{service: service, listings: listings, templates: templates}, nil
}

// Search selects templates. An empty field selects them all.
type Search struct {
	// Text is looked for in the name and the summary, in every language, whatever the
	// case and the accents.
	Text                string
	Category, ServiceID string
	Limit               int
	Cursor              string
}

// Card is a template in a list.
type Card struct {
	Slug, Category, Color string
	Name, Summary         Text
	Featured              bool
	// Services is the chain: the service of each step, in order.
	Services  []string
	Version   int
	UpdatedAt string
}

// Page is a page of a search.
type Page struct {
	Cards []Card
	// Next is the cursor of the next page, empty on the last one.
	Next string
	// Total counts the templates found, on every page.
	Total int
}

// Detail is a template with what a user needs to install it.
type Detail struct {
	Card
	Description Text
	Steps       []Step
	Needs       []Requirement
	Settings    []TemplateSetting
}

// Step is a node of a template.
type Step struct {
	NodeID, Kind           string
	ServiceID, ComponentID string
	Title                  Text
}

// TemplateSetting is a setting with what the template proposes.
type TemplateSetting struct {
	Setting
	// Suggestion is used when the user gives no value; zero when there is none.
	Suggestion Text
	Example    string
}

// List returns the published templates that match, the featured ones first, then by slug.
func (t *Templates) List(ctx context.Context, search Search) (Page, error) {
	limit := search.Limit
	switch {
	case limit == 0:
		limit = app.DefaultLimit
	case limit < 0 || limit > app.MaxLimit:
		return Page{}, apperr.New(apperr.RequestInvalid, fmt.Sprintf("The limit is 1 to %d.", app.MaxLimit))
	}
	after, err := base64.RawURLEncoding.DecodeString(search.Cursor)
	if err != nil {
		return Page{}, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
	}
	published, err := t.published(ctx)
	if err != nil {
		return Page{}, err
	}
	found := slices.DeleteFunc(published, func(c Card) bool { return !search.matches(c) })
	slices.SortFunc(found, func(a, b Card) int { return cmp.Compare(a.position(), b.position()) })

	page := Page{Total: len(found)}
	page.Cards = slices.DeleteFunc(found, func(c Card) bool { return c.position() <= string(after) })
	if len(page.Cards) > limit {
		page.Cards = page.Cards[:limit]
		page.Next = base64.RawURLEncoding.EncodeToString([]byte(page.Cards[limit-1].position()))
	}
	return page, nil
}

// position orders the cards, and tells where a page ends.
func (c Card) position() string {
	if c.Featured {
		return "0" + c.Slug
	}
	return "1" + c.Slug
}

func (s Search) matches(c Card) bool {
	texts := searchable(strings.Join([]string{c.Name.En, c.Name.Fr, c.Summary.En, c.Summary.Fr}, "\n"))
	return (s.Category == "" || s.Category == c.Category) &&
		(s.ServiceID == "" || slices.Contains(c.Services, s.ServiceID)) &&
		strings.Contains(texts, searchable(strings.TrimSpace(s.Text)))
}

// searchable keeps what counts in a search: neither the case nor the accents, whether
// they are typed as one character or two, nor the shape of an apostrophe.
func searchable(text string) string {
	bare := strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case r == '’':
			return '\''
		}
		return r
	}, norm.NFD.String(strings.ToLower(text)))
	return norm.NFC.String(bare)
}

// Get returns a published template, with what the user of the call has of each service.
func (t *Templates) Get(ctx context.Context, slug string) (Detail, error) {
	found, card, err := t.find(ctx, slug)
	if err != nil {
		return Detail{}, err
	}
	known, err := t.service.services.Known(ctx)
	if err != nil {
		return Detail{}, err
	}
	detail := Detail{Card: card, Description: found.Description, Needs: found.source(English).requirements(known)}
	for _, n := range found.Graph.Nodes {
		detail.Steps = append(detail.Steps, Step{
			NodeID: n.ID, Kind: n.Kind, ServiceID: n.ServiceID, ComponentID: n.ComponentID, Title: found.Steps[n.ID],
		})
	}
	nodes := found.Graph.byID()
	for _, s := range found.Settings {
		described, _ := setting{NodeID: s.NodeID, Param: s.Param}.describe(known.Catalogue, nodes)
		described.Label = s.Label
		detail.Settings = append(detail.Settings, TemplateSetting{Setting: described, Suggestion: s.Suggestion, Example: s.Example})
	}
	return detail, nil
}

// Card returns what a list shows of a published template.
func (t *Templates) Card(ctx context.Context, slug string) (Card, error) {
	_, card, err := t.find(ctx, slug)
	return card, err
}

// Install creates a workflow of the user from a published template, like Import does
// from a file. A setting that the order does not name takes the suggestion of the
// template, in language; one given empty stays empty.
func (t *Templates) Install(ctx context.Context, userID uuid.UUID, slug, language string, order Order) (app.Workflow, error) {
	if language != English && language != French {
		return app.Workflow{}, apperr.New(apperr.RequestInvalid, "The language is en or fr.")
	}
	// Before the suggestions, which another version of the template may change.
	request, err := order.request("install", slug, language)
	if err != nil {
		return app.Workflow{}, err
	}
	return t.service.create(ctx, userID, request, order, func() (source, error) {
		found, _, err := t.find(ctx, slug)
		if err != nil {
			return source{}, err
		}
		return found.source(language), nil
	})
}

func (t *Templates) find(ctx context.Context, slug string) (*official, Card, error) {
	published, err := t.published(ctx)
	if err != nil {
		return nil, Card{}, err
	}
	i := slices.IndexFunc(published, func(c Card) bool { return c.Slug == slug })
	if i < 0 {
		return nil, Card{}, apperr.New(apperr.StoreNotFound, "The Store has no such template.")
	}
	j := slices.IndexFunc(t.templates, func(o official) bool { return o.slug == slug })
	return &t.templates[j], published[i], nil
}

func (t *Templates) published(ctx context.Context) ([]Card, error) {
	listings, err := t.listings.Listings(ctx)
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The Store cannot be read.")
	}
	var cards []Card
	for i := range t.templates {
		from := &t.templates[i]
		listing, decided := listings[from.slug]
		if !decided {
			listing = Listing{Published: true, Featured: from.Featured}
		}
		if listing.Published {
			cards = append(cards, Card{
				Slug: from.slug, Category: from.Category, Color: from.Color, Name: from.Name, Summary: from.Summary,
				Featured: listing.Featured, Services: from.services(), Version: from.Version, UpdatedAt: from.UpdatedAt,
			})
		}
	}
	return cards, nil
}
