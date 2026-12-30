// Package spotify is the Spotify provider: it watches the liked songs and the
// playback of a user and adds tracks to a playlist (docs/en/providers/spotify.md).
package spotify

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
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
	apiURL = "https://api.spotify.com/v1"
	// defaultWait is used when Spotify limits the requests without saying for
	// how long; maxWait bounds an announced delay.
	defaultWait = 30 * time.Second
	maxWait     = 24 * time.Hour
	// quotaExceeded is the reason of a 429 that must not be retried.
	quotaExceeded = "QUOTA_EXCEEDED"
)

var (
	// playlistPattern accepts what a user can copy from Spotify and captures the
	// id, the only part that goes into a URL.
	playlistPattern = regexp.MustCompile(`^(?:spotify:playlist:|https://open\.spotify\.com/(?:intl-[a-z]{2}(?:-[A-Za-z]{2})?/)?playlist/)?([A-Za-z0-9]{1,64})(?:\?[A-Za-z0-9=&_-]*)?$`)
	trackPattern    = regexp.MustCompile(`^spotify:track:[A-Za-z0-9]{1,64}$`)
)

// Account names the Spotify account that an access token belongs to.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	var user struct {
		ID          string `json:"id"`
		AccountID   string `json:"account_id"`
		DisplayName string `json:"display_name"`
	}
	call := catalog.Call{Client: client, AccessToken: accessToken}
	resp, err := send(ctx, call, http.MethodGet, "/me", nil)
	if err != nil {
		return catalog.Account{}, fmt.Errorf("spotify: read the account: %w", err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil || user.ID == "" {
		return catalog.Account{}, fmt.Errorf("spotify: read the account: %w", catalog.ErrUnreadable)
	}
	// Spotify asks to link accounts by account_id.
	return catalog.Account{ID: cmp.Or(user.AccountID, user.ID), Label: cmp.Or(user.DisplayName, user.ID)}, nil
}

// send calls the API with the token of the user. It returns a 2xx answer, whose
// body the caller closes, and turns the others into the errors of the connector
// contract.
func send(ctx context.Context, call catalog.Call, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, apiURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("spotify: build the request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+call.AccessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := call.Client.Do(req)
	if err != nil {
		return nil, apperr.Wrap(apperr.ProviderUnavailable, err, "Spotify cannot be reached for now.")
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	defer resp.Body.Close()
	cause := fmt.Errorf("spotify: %w", catalog.StatusError(resp.StatusCode))
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, catalog.ErrTokenRejected
	case resp.StatusCode == http.StatusTooManyRequests:
		// Spotify asks not to retry a request that exhausted a quota.
		answer, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		if bytes.Contains(answer, []byte(quotaExceeded)) {
			cause = fmt.Errorf("spotify: %w", catalog.Refused(resp.StatusCode, quotaExceeded, quotaExceeded))
			return nil, apperr.Wrap(apperr.ProviderRejected, cause, "The Spotify quota of the product is used up.")
		}
		return nil, catalog.RateLimitedError{RetryAfter: retryAfter(resp.Header), Status: resp.StatusCode}
	case resp.StatusCode >= http.StatusInternalServerError:
		return nil, apperr.Wrap(apperr.ProviderUnavailable, cause, "Spotify fails for now.")
	default:
		return nil, apperr.Wrap(apperr.ProviderRejected, cause,
			"Spotify refuses the request: the item is missing or this account cannot access it.")
	}
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.ParseInt(header.Get("Retry-After"), 10, 64)
	if err != nil || seconds <= 0 {
		return defaultWait
	}
	return time.Duration(min(seconds, int64(maxWait/time.Second))) * time.Second
}

// decode reads a JSON answer.
func decode(resp *http.Response, into any) error {
	err := json.NewDecoder(resp.Body).Decode(into)
	switch {
	case errors.Is(err, egress.ErrResponseTooLarge):
		// The same answer would be too large again: retrying cannot succeed.
		return apperr.Wrap(apperr.ProviderRejected, err, "The answer of Spotify is too large to be read.")
	case err != nil:
		return apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of Spotify is unreadable.")
	}
	return nil
}

// AddToPlaylist appends a track to a playlist. It takes no idempotency key:
// Spotify has none.
func AddToPlaylist(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	playlist, _ := call.Params["playlist"].(string)
	id := playlistPattern.FindStringSubmatch(playlist)
	if id == nil {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A playlist is given by its link, its URI or its id.")
	}
	track, _ := call.Params["track_uri"].(string)
	if !trackPattern.MatchString(track) {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A track is given as spotify:track:id.")
	}
	payload, err := json.Marshal(map[string][]string{"uris": {track}})
	if err != nil {
		return nil, fmt.Errorf("spotify: encode the track: %w", err)
	}
	// The id holds only letters and digits: it cannot change the path.
	resp, err := send(ctx, call, http.MethodPost, "/playlists/"+id[1]+"/items", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var added struct {
		SnapshotID string `json:"snapshot_id"`
	}
	// The track is added once Spotify accepts it: an unreadable answer must not
	// fail the step, which could then add it again.
	_ = json.NewDecoder(resp.Body).Decode(&added)
	outputs := map[string]any{}
	if added.SnapshotID != "" {
		outputs["snapshot_id"] = added.SnapshotID
	}
	return outputs, nil
}
