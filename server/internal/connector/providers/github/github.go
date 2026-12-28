// Package github is the GitHub provider: it watches the issues, the pull
// requests, the commits and the releases of a repository, opens, comments
// and labels issues (docs/en/providers/github.md).
package github

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

// Manifest declares the provider.
//
//go:embed manifest.yaml
var Manifest []byte

const (
	apiURL     = "https://api.github.com"
	apiVersion = "2022-11-28"
	// When GitHub limits the requests without saying for how long, it asks to
	// wait at least one minute. Its hourly limit bounds the longest delay.
	minWait = time.Minute
	maxWait = time.Hour
)

var (
	repositoryPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,39}/[A-Za-z0-9._-]{1,100}$`)
	numberPattern     = regexp.MustCompile(`^[1-9][0-9]{0,9}$`)
)

// Account names the GitHub account that an access token belongs to.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	resp, err := send(ctx, catalog.Call{Client: client, AccessToken: accessToken}, http.MethodGet, "/user", nil, "")
	if err != nil {
		return catalog.Account{}, fmt.Errorf("github: read the account: %w", err)
	}
	defer resp.Body.Close()
	var user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil || user.ID == 0 {
		return catalog.Account{}, fmt.Errorf("github: read the account: %w", catalog.ErrUnreadable)
	}
	return catalog.Account{ID: strconv.FormatInt(user.ID, 10), Label: user.Login}, nil
}

// repository returns the parameter repository and the path of its API. Its two
// parts are checked so that the path cannot name anything else.
func repository(params map[string]any) (name, path string, err error) {
	name, _ = params["repository"].(string)
	owner, repo, _ := strings.Cut(name, "/")
	if !repositoryPattern.MatchString(name) || repo == "." || repo == ".." {
		return "", "", apperr.New(apperr.WorkflowInvalidParam, "A repository is written owner/name.")
	}
	return name, "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo), nil
}

// send calls the API with the token of the user. It returns the answers 2xx and
// 304, whose body the caller closes, and turns the others into the errors of the
// connector contract.
func send(ctx context.Context, call catalog.Call, method, path string, body io.Reader, etag string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, apiURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("github: build the request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+call.AccessToken)
	req.Header.Set("User-Agent", "area-connector")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := call.Client.Do(req)
	if err != nil {
		return nil, apperr.Wrap(apperr.ProviderUnavailable, err, "GitHub cannot be reached for now.")
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == http.StatusNotModified && etag != "" {
		return resp, nil
	}
	defer resp.Body.Close()
	cause := fmt.Errorf("github: %w", catalog.StatusError(resp.StatusCode))
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, catalog.ErrTokenRejected
	case limited(resp):
		return nil, catalog.RateLimitedError{RetryAfter: retryAfter(resp.Header), Status: resp.StatusCode}
	case resp.StatusCode >= http.StatusInternalServerError:
		return nil, apperr.Wrap(apperr.ProviderUnavailable, cause, "GitHub fails for now.")
	default:
		return nil, apperr.Wrap(apperr.ProviderRejected, cause,
			"GitHub refuses the request: the repository, or what is named in it, is missing, moved or not accessible.")
	}
}

// readList reads a page of a list into items. changed is false when the list is
// the one that etag names; tag names the list that was read.
func readList[T any](ctx context.Context, call catalog.Call, path, etag string, items *[]T) (changed bool, tag string, err error) {
	resp, err := send(ctx, call, http.MethodGet, path, nil, etag)
	if err != nil {
		return false, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return false, etag, nil
	}
	if err := json.NewDecoder(resp.Body).Decode(items); err != nil {
		return false, "", unreadable(err)
	}
	// An empty list is written []: anything else says nothing of the repository.
	if *items == nil {
		return false, "", unreadable(catalog.ErrUnreadable)
	}
	return true, resp.Header.Get("ETag"), nil
}

// unreadable is the error of an accepted request whose answer cannot be used.
func unreadable(err error) error {
	if errors.Is(err, egress.ErrResponseTooLarge) {
		// The same answer would be too large again: retrying cannot succeed.
		return apperr.Wrap(apperr.ProviderRejected, err, "The answer of GitHub is too large to be read.")
	}
	return apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of GitHub is unreadable.")
}

// limited tells a rate limit from a refusal: GitHub answers 403 for both.
func limited(resp *http.Response) bool {
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return true
	case http.StatusForbidden:
		if resp.Header.Get("Retry-After") != "" || resp.Header.Get("X-RateLimit-Remaining") == "0" {
			return true
		}
		// A secondary limit may only be said in the message.
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return bytes.Contains(message, []byte("rate limit"))
	default:
		return false
	}
}

// retryAfter reads the delay before the next request: Retry-After, or else the
// reset of the hourly limit, counted from the clock of GitHub.
func retryAfter(header http.Header) time.Duration {
	if seconds, err := strconv.ParseInt(header.Get("Retry-After"), 10, 64); err == nil && seconds > 0 {
		return time.Duration(min(seconds, int64(maxWait/time.Second))) * time.Second
	}
	reset, err := strconv.ParseInt(header.Get("X-RateLimit-Reset"), 10, 64)
	now, dateErr := http.ParseTime(header.Get("Date"))
	if header.Get("X-RateLimit-Remaining") == "0" && err == nil && dateErr == nil {
		if wait := time.Unix(reset, 0).Sub(now); wait > 0 {
			return min(wait, maxWait)
		}
	}
	return minWait
}
