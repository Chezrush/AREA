package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

type label struct {
	Name string `json:"name"`
}

// AddLabel adds a label to an issue or a pull request. It takes no idempotency
// key: adding a label that is already there changes nothing. GitHub creates a
// label that the repository does not have, so the label is looked for first.
func AddLabel(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	issue, err := issuePath(call.Params)
	if err != nil {
		return nil, err
	}
	name, _ := call.Params["label"].(string)
	// The two names that would leave the path of the labels.
	if strings.TrimSpace(name) == "" || name == "." || name == ".." {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "This is not the name of a label.")
	}
	known, err := findLabel(ctx, call, name)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(map[string][]string{"labels": {known}})
	if err != nil {
		return nil, fmt.Errorf("github: encode the label: %w", err)
	}
	resp, err := send(ctx, call, http.MethodPost, issue+"/labels", bytes.NewReader(payload), "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var labels []label
	// The label is there once GitHub accepts it, even with an unreadable answer.
	if err := json.NewDecoder(resp.Body).Decode(&labels); err == nil && labels != nil && !holds(labels, known) {
		return nil, apperr.New(apperr.ProviderRejected, "GitHub did not add the label: this account may not label the issues of the repository.")
	}
	return map[string]any{"label": known}, nil
}

// findLabel returns the name of a label as the repository writes it: GitHub
// ignores the case.
func findLabel(ctx context.Context, call catalog.Call, name string) (string, error) {
	_, path, err := repository(call.Params)
	if err != nil {
		return "", err
	}
	resp, err := send(ctx, call, http.MethodGet, path+"/labels/"+url.PathEscape(name), nil, "")
	if status, ok := errors.AsType[catalog.StatusError](err); ok && status == http.StatusNotFound {
		return "", apperr.Wrap(apperr.ProviderRejected, err,
			"The repository has no such label, or is not accessible. The label is not created.")
	}
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var found label
	if err := json.NewDecoder(resp.Body).Decode(&found); err != nil {
		return "", unreadable(err)
	}
	if !strings.EqualFold(found.Name, name) {
		return "", unreadable(catalog.ErrUnreadable)
	}
	return found.Name, nil
}

func holds(labels []label, name string) bool {
	for _, l := range labels {
		if strings.EqualFold(l.Name, name) {
			return true
		}
	}
	return false
}
