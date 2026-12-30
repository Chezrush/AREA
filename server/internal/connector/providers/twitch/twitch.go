// Package twitch is the Twitch provider: it watches the channels that a user
// follows and the followers of their own, posts in chats and
// changes the title of the channel (docs/en/providers/twitch.md).
package twitch

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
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
	apiURL      = "https://api.twitch.tv/helix"
	validateURL = "https://id.twitch.tv/oauth2/validate"
	channelURL  = "https://www.twitch.tv/"
	// pageSize is the largest page that Twitch gives.
	pageSize = 100
	// defaultWait is used when Twitch limits the requests without saying for how
	// long; maxWait bounds an announced delay, whose bucket refills in a minute.
	defaultWait = 30 * time.Second
	maxWait     = time.Hour
)

// session is a call whose access token Twitch has just validated.
type session struct {
	catalog.Call
	// ClientID goes with every request of the API.
	ClientID string
	UserID   string
	Login    string
}

// open validates the access token of call. Twitch requires it at least once an
// hour from an application that keeps tokens; doing it before each use needs no
// state, and the answer names the user and the client that the API asks for. A
// token without scope is refused, unless scope is empty: some endpoints answer
// nothing instead of an error.
func open(ctx context.Context, call catalog.Call, scope string) (session, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, validateURL, http.NoBody)
	if err != nil {
		return session{}, fmt.Errorf("twitch: build the validation request: %w", err)
	}
	req.Header.Set("Authorization", "OAuth "+call.AccessToken)
	var validated struct {
		ClientID string   `json:"client_id"`
		UserID   string   `json:"user_id"`
		Login    string   `json:"login"`
		Scopes   []string `json:"scopes"`
	}
	if _, err := do(call, req, &validated); err != nil {
		return session{}, err
	}
	if validated.ClientID == "" || validated.UserID == "" {
		return session{}, unreadable(catalog.ErrUnreadable)
	}
	if scope != "" && !slices.Contains(validated.Scopes, scope) {
		return session{}, catalog.ErrTokenRejected
	}
	return session{Call: call, ClientID: validated.ClientID, UserID: validated.UserID, Login: validated.Login}, nil
}

// Account names the Twitch account that an access token belongs to.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	s, err := open(ctx, catalog.Call{Client: client, AccessToken: accessToken}, "")
	if err != nil {
		return catalog.Account{}, fmt.Errorf("twitch: read the account: %w", err)
	}
	return catalog.Account{ID: s.UserID, Label: cmp.Or(s.Login, s.UserID)}, nil
}

// send calls the API with the token of the user and reads a 2xx answer into into,
// unless it is nil. The status is 0 without an answer; any status but 2xx is an error of the
// connector contract.
func (s session) send(ctx context.Context, method, path string, body []byte, into any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, apiURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("twitch: build the request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.AccessToken)
	req.Header.Set("Client-Id", s.ClientID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return do(s.Call, req, into)
}

// do sends a request, with the results of send.
func do(call catalog.Call, req *http.Request, into any) (int, error) {
	resp, err := call.Client.Do(req)
	if err != nil {
		return 0, apperr.Wrap(apperr.ProviderUnavailable, err, "Twitch cannot be reached for now.")
	}
	defer resp.Body.Close()
	cause := fmt.Errorf("twitch: %w", catalog.StatusError(resp.StatusCode))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
	// Also the answer for a scope that the user did not grant.
	case resp.StatusCode == http.StatusUnauthorized:
		return resp.StatusCode, catalog.ErrTokenRejected
	case resp.StatusCode == http.StatusTooManyRequests:
		return resp.StatusCode, catalog.RateLimitedError{RetryAfter: retryAfter(resp.Header, call.Now)}
	case resp.StatusCode >= http.StatusInternalServerError:
		return resp.StatusCode, apperr.Wrap(apperr.ProviderUnavailable, cause, "Twitch fails for now.")
	default:
		return resp.StatusCode, apperr.Wrap(apperr.ProviderRejected, cause, "Twitch refuses the request.")
	}
	if into == nil {
		return resp.StatusCode, nil
	}
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		return resp.StatusCode, unreadable(err)
	}
	return resp.StatusCode, nil
}

func unreadable(err error) error {
	if errors.Is(err, egress.ErrResponseTooLarge) {
		// The same answer would be too large again: retrying cannot succeed.
		return apperr.Wrap(apperr.ProviderRejected, err, "The answer of Twitch is too large to be read.")
	}
	return apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of Twitch is unreadable.")
}

// retryAfter reads when the bucket of the user is full again, a Unix time.
func retryAfter(header http.Header, now time.Time) time.Duration {
	reset, err := strconv.ParseInt(header.Get("Ratelimit-Reset"), 10, 64)
	if err != nil {
		return defaultWait
	}
	wait := time.Unix(reset, 0).Sub(now)
	if wait <= 0 {
		return defaultWait
	}
	return min(wait, maxWait)
}

// pagination is the end of every list; Cursor is empty on the last page.
type pagination struct {
	Cursor string `json:"cursor"`
}
