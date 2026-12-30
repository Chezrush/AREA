package google

import (
	"context"
	"net/http"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// MailLabels lists the labels of the mailbox, those of Gmail included. Gmail
// gives them all at once, so there is no next page.
func MailLabels(ctx context.Context, call catalog.Call, _, cursor string) (catalog.OptionPage, error) {
	if cursor != "" {
		return catalog.OptionPage{}, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
	}
	var answer struct {
		Labels []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"labels"`
	}
	if _, err := send(ctx, call, http.MethodGet, gmailURL+"/labels", nil, &answer); err != nil {
		return catalog.OptionPage{}, err
	}
	var page catalog.OptionPage
	for _, l := range answer.Labels {
		page.Options = append(page.Options, catalog.Option{Value: l.ID, Label: l.Name})
	}
	return page, nil
}
