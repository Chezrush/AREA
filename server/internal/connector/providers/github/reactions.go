package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// CommentIssue comments on an issue. It takes no idempotency key: GitHub has
// none for comments.
func CommentIssue(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	path, err := issuePath(call.Params)
	if err != nil {
		return nil, err
	}
	text, _ := call.Params["body"].(string)
	made, err := create(ctx, call, path+"/comments", map[string]string{"body": text})
	if err != nil {
		return nil, err
	}
	outputs := made.outputs()
	if made.ID != 0 {
		outputs["comment_id"] = strconv.FormatInt(made.ID, 10)
	}
	return outputs, nil
}

// CreateIssue opens an issue. It takes no idempotency key: GitHub has none for
// issues.
func CreateIssue(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	_, path, err := repository(call.Params)
	if err != nil {
		return nil, err
	}
	title, _ := call.Params["title"].(string)
	title = strings.TrimSpace(singleLine(title))
	if title == "" {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "An issue needs a title.")
	}
	content := map[string]string{"title": title}
	if body, _ := call.Params["body"].(string); body != "" {
		content["body"] = body
	}
	made, err := create(ctx, call, path+"/issues", content)
	if err != nil {
		return nil, err
	}
	outputs := made.outputs()
	if made.Number != 0 {
		outputs["issue_number"] = strconv.FormatInt(made.Number, 10)
	}
	return outputs, nil
}

// issuePath returns the path of the API for the issue that the parameters name.
func issuePath(params map[string]any) (string, error) {
	_, path, err := repository(params)
	if err != nil {
		return "", err
	}
	number, _ := params["issue_number"].(string)
	if !numberPattern.MatchString(number) {
		return "", apperr.New(apperr.WorkflowInvalidParam, "An issue number is a positive integer.")
	}
	return path + "/issues/" + number, nil
}

// created is what GitHub says of what it has just created.
type created struct {
	ID     int64  `json:"id"`
	Number int64  `json:"number"`
	URL    string `json:"html_url"`
}

// outputs leaves out a key that GitHub did not give: a later reference to it then
// fails as missing, instead of being replaced by a made-up value.
func (c created) outputs() map[string]any {
	outputs := map[string]any{}
	if c.URL != "" {
		outputs["url"] = c.URL
	}
	return outputs
}

func create(ctx context.Context, call catalog.Call, path string, content map[string]string) (created, error) {
	payload, err := json.Marshal(content)
	if err != nil {
		return created{}, fmt.Errorf("github: encode the request: %w", err)
	}
	resp, err := send(ctx, call, http.MethodPost, path, bytes.NewReader(payload), "")
	if err != nil {
		return created{}, err
	}
	defer resp.Body.Close()
	// It exists once GitHub accepts it: an unreadable answer must not fail the
	// step, which could then create it again.
	var made created
	_ = json.NewDecoder(resp.Body).Decode(&made)
	return made, nil
}
