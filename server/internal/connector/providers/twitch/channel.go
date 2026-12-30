package twitch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

type category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UpdateChannel changes the title of the channel of the user, and its category
// when one is given. Nothing changes when the category is unknown. Repeating it
// leaves the same channel, so it needs no idempotency key.
func UpdateChannel(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	title, _ := call.Params["title"].(string)
	name, _ := call.Params["category"].(string)
	s, err := open(ctx, call, "channel:manage:broadcast")
	if err != nil {
		return nil, err
	}
	changes := map[string]string{"title": title}
	outputs := map[string]any{"title": title, "url": channelURL + s.Login}
	if name = strings.TrimSpace(name); name != "" {
		found, err := s.category(ctx, name)
		if err != nil {
			return nil, err
		}
		changes["game_id"] = found.ID
		outputs["category"] = found.Name
	}
	payload, err := json.Marshal(changes)
	if err != nil {
		return nil, fmt.Errorf("twitch: encode the channel: %w", err)
	}
	path := "/channels?" + url.Values{"broadcaster_id": {s.UserID}}.Encode()
	if _, err := s.send(ctx, http.MethodPatch, path, payload, nil); err != nil {
		return nil, err
	}
	return outputs, nil
}

// category finds a category by its name, whatever the case. The exact name is
// asked for first: the search also returns those that only look like it, and the
// right one can be past its first page.
func (s session) category(ctx context.Context, name string) (category, error) {
	for _, path := range []string{
		"/games?" + url.Values{"name": {name}}.Encode(),
		"/search/categories?" + url.Values{"query": {name}, "first": {strconv.Itoa(pageSize)}}.Encode(),
	} {
		var found struct {
			Data []category `json:"data"`
		}
		if _, err := s.send(ctx, http.MethodGet, path, nil, &found); err != nil {
			return category{}, err
		}
		for _, item := range found.Data {
			if item.ID != "" && strings.EqualFold(item.Name, name) {
				return item, nil
			}
		}
	}
	return category{}, apperr.New(apperr.WorkflowInvalidParam, "Twitch has no category of this name.")
}
