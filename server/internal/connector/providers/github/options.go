package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

const (
	// optionsPageSize is the largest page that GitHub gives.
	optionsPageSize = 100
	// maxOptionsPage is far beyond what a user goes through.
	maxOptionsPage = 1000
)

// Repositories lists the public repositories that the user can reach, as the
// owner, a collaborator or a member of an organization: the last pushed first.
// The scope of the connection gives no other. A repository whose issues can be
// neither opened nor commented, because it is archived, disabled or has issues
// turned off, is left out.
func Repositories(ctx context.Context, call catalog.Call, _, cursor string) (catalog.OptionPage, error) {
	var repositories []struct {
		FullName string `json:"full_name"`
		Archived bool   `json:"archived"`
		Disabled bool   `json:"disabled"`
		// HasIssues is optional in the answer of GitHub: absent, they are on.
		HasIssues *bool `json:"has_issues"`
	}
	next, err := optionPage(ctx, call, "/user/repos?visibility=public&sort=pushed", cursor, &repositories)
	if err != nil {
		return catalog.OptionPage{}, err
	}
	page := catalog.OptionPage{Next: next}
	for _, r := range repositories {
		if r.Archived || r.Disabled || (r.HasIssues != nil && !*r.HasIssues) {
			continue
		}
		page.Options = append(page.Options, catalog.Option{Value: r.FullName, Label: r.FullName})
	}
	return page, nil
}

// Labels lists the labels of the repository given as parent.
func Labels(ctx context.Context, call catalog.Call, parent, cursor string) (catalog.OptionPage, error) {
	_, path, err := repository(map[string]any{"repository": parent})
	if err != nil {
		return catalog.OptionPage{}, apperr.New(apperr.RequestInvalid, "The parent is a repository, written owner/name.")
	}
	var labels []struct {
		Name string `json:"name"`
	}
	next, err := optionPage(ctx, call, path+"/labels?", cursor, &labels)
	if err != nil {
		return catalog.OptionPage{}, err
	}
	page := catalog.OptionPage{Next: next}
	for _, l := range labels {
		page.Options = append(page.Options, catalog.Option{Value: l.Name, Label: l.Name})
	}
	return page, nil
}

// optionPage reads one page of a list of GitHub into items and returns the
// cursor of the next one: a page number, since the address that GitHub gives
// would let a client choose where the token is sent.
func optionPage(ctx context.Context, call catalog.Call, path, cursor string, items any) (string, error) {
	page := 1
	if cursor != "" {
		var err error
		if page, err = strconv.Atoi(cursor); err != nil || page < 1 || page > maxOptionsPage {
			return "", apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
	}
	resp, err := send(ctx, call, http.MethodGet, fmt.Sprintf("%s&per_page=%d&page=%d", path, optionsPageSize, page), nil, "")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(items)
	switch {
	case errors.Is(err, egress.ErrResponseTooLarge):
		return "", apperr.Wrap(apperr.ProviderRejected, err, "The answer of GitHub is too large to be read.")
	case err != nil:
		return "", apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of GitHub is unreadable.")
	}
	if page == maxOptionsPage || !strings.Contains(resp.Header.Get("Link"), `rel="next"`) {
		return "", nil
	}
	return strconv.Itoa(page + 1), nil
}
