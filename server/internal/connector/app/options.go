package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	// maxOptionPages bounds the pages of a provider that one request reads. A
	// search that finds little in them goes on at the next request.
	maxOptionPages = 5
	// maxParentBytes, maxSearchBytes and maxCursorBytes are the bounds of the API
	// contract, which counts characters.
	maxParentBytes = 512 * utf8.UTFMax
	maxSearchBytes = 100 * utf8.UTFMax
	maxCursorBytes = 512
	// maxOptionValue drops a value that no parameter could hold, and maxOptionLabel
	// cuts a name that no screen could show.
	maxOptionValue = 1024
	maxOptionLabel = 200
)

// OptionQuery asks for the choices of a parameter.
type OptionQuery struct {
	UserID     uuid.UUID
	ProviderID string
	Source     string
	// Parent is the value of the parameter that the source depends on.
	Parent string
	// Search keeps the choices whose label or value holds it, whatever the case.
	Search string
	// Limit is the default page size when 0.
	Limit  int
	Cursor string
}

// optionPosition is where the next page of the API starts: a page of the
// provider, and a choice in it.
type optionPosition struct {
	Page  string `json:"p,omitempty"`
	Index int    `json:"i,omitempty"`
}

// Options returns one page of the choices of a source, and the cursor of the
// next one, empty on the last. A page can hold fewer choices than asked, even
// none, and still have a next one.
func (r *Runner) Options(ctx context.Context, ask OptionQuery) ([]catalog.Option, string, error) {
	provider := r.providers[ask.ProviderID]
	source, known := provider.Options[ask.Source]
	if !known {
		return nil, "", apperr.New(apperr.OptionsUnknownSource, "The service has no such list of choices.")
	}
	at, err := checkOptionQuery(&ask, source)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, r.settings.OptionsTimeout)
	defer cancel()
	component := Component{UserID: ask.UserID, ProviderID: ask.ProviderID, ID: ask.Source}
	// The connection is read before the cache: a lost one never shows its choices.
	s, err := r.open(ctx, component, provider.OAuth)
	if err != nil {
		return nil, "", err
	}

	search := strings.ToLower(ask.Search)
	var found []catalog.Option
	for range maxOptionPages {
		page, err := r.optionPage(ctx, component, &s, source.Handler, ask.Parent, at.Page)
		if err != nil && len(found) == 0 {
			return nil, "", err
		}
		if err != nil {
			// What was found is not lost: the next request meets the failure.
			break
		}
		for ; at.Index < len(page.Options); at.Index++ {
			option := page.Options[at.Index]
			if !strings.Contains(strings.ToLower(option.Label), search) && !strings.Contains(strings.ToLower(option.Value), search) {
				continue
			}
			if len(found) == ask.Limit {
				next, err := at.encode()
				return found, next, err
			}
			found = append(found, option)
		}
		if page.Next == "" {
			return found, "", nil
		}
		at = optionPosition{Page: page.Next}
		if len(found) == ask.Limit {
			break
		}
	}
	next, err := at.encode()
	return found, next, err
}

// checkOptionQuery completes ask and reads its cursor.
func checkOptionQuery(ask *OptionQuery, source catalog.OptionSource) (optionPosition, error) {
	var at optionPosition
	if ask.Limit == 0 {
		ask.Limit = defaultPageSize
	}
	if !source.NeedsParent {
		ask.Parent = ""
	}
	invalid := ""
	switch {
	case ask.Limit < 1 || ask.Limit > maxPageSize:
		invalid = "The limit is between 1 and 100."
	case source.NeedsParent && ask.Parent == "":
		invalid = "This list depends on another parameter: give its value as parent."
	case len(ask.Parent) > maxParentBytes || len(ask.Search) > maxSearchBytes:
		invalid = "The parent or the search is too long."
	case ask.Cursor != "" && !at.decode(ask.Cursor):
		invalid = "The cursor is unreadable."
	}
	if invalid != "" {
		return at, apperr.New(apperr.RequestInvalid, invalid)
	}
	return at, nil
}

func (p *optionPosition) decode(cursor string) bool {
	if len(cursor) > maxCursorBytes {
		return false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	return err == nil && json.Unmarshal(decoded, p) == nil && p.Index >= 0
}

func (p *optionPosition) encode() (string, error) {
	encoded, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode the cursor of options: %w", err)
	}
	cursor := base64.RawURLEncoding.EncodeToString(encoded)
	if len(cursor) > maxCursorBytes {
		return "", fmt.Errorf("the page name of a provider is too long: %d bytes", len(p.Page))
	}
	return cursor, nil
}

// optionPage returns one page of the provider, from the cache when the same one
// was read recently: a search as the user types reads it only once. s takes the
// token that replaces a refused one, for the next page.
func (r *Runner) optionPage(ctx context.Context, component Component, s *session, handler catalog.ListOptions, parent, cursor string) (catalog.OptionPage, error) {
	// The account is part of the key: authorizing another one keeps the connection.
	key, err := digest(s.stored.ConnectionID.String(), s.stored.AccountID, component.ID, parent, cursor)
	if err != nil {
		return catalog.OptionPage{}, err
	}
	if page, ok := r.options.get(string(key), r.connections.clock.Now()); ok {
		return page, nil
	}
	var page catalog.OptionPage
	err = r.attempt(ctx, component, s, func(call catalog.Call) error {
		var err error
		page, err = handler(ctx, call, parent, cursor)
		if limited, ok := rateLimit(err); ok && limited.RetryAfter <= 0 {
			// The API always says how long to wait.
			return catalog.RateLimitedError{RetryAfter: defaultRetryAfter}
		}
		return err
	})
	if err != nil {
		return catalog.OptionPage{}, err
	}
	page.Options = usableOptions(page.Options)
	r.options.put(string(key), page, r.connections.clock.Now())
	return page, nil
}

// usableOptions leaves out the values that a parameter cannot hold as they are,
// and makes every label one that can be shown.
func usableOptions(options []catalog.Option) []catalog.Option {
	usable := make([]catalog.Option, 0, len(options))
	for _, option := range options {
		if option.Value == "" || len(option.Value) > maxOptionValue || clean(option.Value) != option.Value {
			continue
		}
		label := []rune(clean(option.Label))
		if len(label) > maxOptionLabel {
			label = label[:maxOptionLabel]
		}
		option.Label = strings.TrimSpace(string(label))
		if option.Label == "" {
			option.Label = option.Value
		}
		usable = append(usable, option)
	}
	return usable
}
