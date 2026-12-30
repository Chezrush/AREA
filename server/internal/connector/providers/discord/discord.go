// Package discord is the Discord provider: it posts messages through the incoming
// webhook that the user creates when connecting (docs/en/providers/discord.md).
package discord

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
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Manifest declares the provider.
//
//go:embed manifest.yaml
var Manifest []byte

const (
	apiURL = "https://discord.com/api/v10"
	// Discord asks every client of its API to name itself this way.
	userAgent = "DiscordBot (area, 1)"
	// A limit with no delay must not be retried at once: Discord bans an address
	// that keeps sending refused requests. maxWait bounds an announced delay.
	minWait = 5 * time.Second
	maxWait = 24 * time.Hour
	// maxContent is the longest message of a webhook.
	maxContent = 2000
)

// reasons names the codes of Discord that help to understand a refused message.
var reasons = map[int]string{
	50006:  "empty_message",
	50035:  "invalid_form_body",
	200000: "blocked_by_automod",
}

var webhookPath = regexp.MustCompile(`^/api(/v[0-9]+)?/webhooks/[0-9]{1,20}/[A-Za-z0-9_-]+$`)

// Account names the Discord account that an access token belongs to.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"/users/@me", http.NoBody)
	if err != nil {
		return catalog.Account{}, fmt.Errorf("discord: build the account request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return catalog.Account{}, fmt.Errorf("discord: read the account: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return catalog.Account{}, fmt.Errorf("discord: read the account: %w", catalog.StatusError(resp.StatusCode))
	}
	var user struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil || user.ID == "" {
		return catalog.Account{}, fmt.Errorf("discord: read the account: %w", catalog.ErrUnreadable)
	}
	return catalog.Account{ID: user.ID, Label: cmp.Or(user.GlobalName, user.Username)}, nil
}

// Secret keeps the URL of the webhook that the token endpoint returns. Anyone
// who holds it can post in the channel, so it is treated like a token.
func Secret(extra func(string) any) (string, error) {
	webhook, _ := extra("webhook").(map[string]any)
	raw, _ := webhook["url"].(string)
	if !validWebhook(raw) {
		return "", errors.New("discord: the token answer holds no usable webhook URL")
	}
	return raw, nil
}

// validWebhook accepts only a webhook of Discord itself: the messages of a user
// must not leave for another host or another route of the API.
func validWebhook(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && (u.Host == "discord.com" || u.Host == "discordapp.com") &&
		u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawPath == "" &&
		webhookPath.MatchString(u.Path)
}

// SendMessage posts the message in the channel of the webhook. It takes no
// idempotency key: Discord has none for webhooks.
func SendMessage(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	// Without a usable webhook only a new authorization can give one.
	if !validWebhook(call.Secret) {
		return nil, catalog.ErrTokenRejected
	}
	message, _ := call.Params["message"].(string)
	mentionHere, _ := call.Params["mention_here"].(bool)
	content, parse := compose(message, mentionHere)
	payload, err := json.Marshal(map[string]any{
		"content":          content,
		"allowed_mentions": map[string]any{"parse": parse},
	})
	if err != nil {
		return nil, fmt.Errorf("discord: encode the message: %w", err)
	}
	// wait=true makes Discord answer with the message it created.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, call.Secret+"?wait=true", bytes.NewReader(payload))
	if err != nil {
		return nil, errors.New("discord: build the message request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := call.Client.Do(req)
	if err != nil {
		// The error of Do quotes the URL, which is the secret: keep only its cause.
		if quoted, ok := errors.AsType[*url.Error](err); ok {
			err = quoted.Err
		}
		return nil, apperr.Wrap(apperr.ProviderUnavailable, err, "Discord cannot be reached for now.")
	}
	defer resp.Body.Close()
	if err := refusal(resp); err != nil {
		return nil, err
	}
	var created struct {
		ID        string `json:"id"`
		ChannelID string `json:"channel_id"`
	}
	// The message is posted once Discord accepts it: an unreadable answer must
	// not fail the step, which could then post it again.
	_ = json.NewDecoder(resp.Body).Decode(&created)
	// A key that Discord did not give is left out: a later reference to it then
	// fails as missing, instead of being replaced by an empty text.
	outputs := map[string]any{}
	if created.ID != "" {
		outputs["message_id"] = created.ID
	}
	if created.ChannelID != "" {
		outputs["channel_id"] = created.ChannelID
	}
	return outputs, nil
}

// compose returns the text to post and the kinds of mention it may notify. The
// message may hold values that strangers wrote, such as an issue title: nothing
// in it is allowed to notify anyone.
func compose(message string, mentionHere bool) (string, []string) {
	if !mentionHere {
		return message, []string{}
	}
	// "everyone" is what lets @here notify, and it covers @everyone too: every @
	// of the message is broken first, so that only the one added here counts.
	text := []rune("@here " + strings.ReplaceAll(message, "@", "@\u200b"))
	return string(text[:min(len(text), maxContent)]), []string{"everyone"}
}

// refusal maps a status of the webhook to the errors of the connector contract.
func refusal(resp *http.Response) error {
	cause := fmt.Errorf("discord: %w", catalog.StatusError(resp.StatusCode))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	// The webhook or its token no longer exists.
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusNotFound:
		return catalog.ErrTokenRejected
	case resp.StatusCode == http.StatusTooManyRequests:
		return catalog.RateLimitedError{RetryAfter: retryAfter(resp), Status: resp.StatusCode}
	case resp.StatusCode >= http.StatusInternalServerError:
		return apperr.Wrap(apperr.ProviderUnavailable, cause, "Discord cannot post the message for now.")
	default:
		var body struct {
			Code int `json:"code"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&body)
		reason := reasons[body.Code]
		cause = fmt.Errorf("discord: %w", catalog.Refused(resp.StatusCode, reason, reason))
		return apperr.Wrap(apperr.ProviderRejected, cause, "Discord refuses the message.")
	}
}

// retryAfter reads the delay in seconds, possibly fractional, from the header or
// else from the body.
func retryAfter(resp *http.Response) time.Duration {
	seconds, err := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64)
	if err != nil {
		var body struct {
			RetryAfter float64 `json:"retry_after"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&body)
		seconds = body.RetryAfter
	}
	if !(seconds > 0) {
		return minWait
	}
	return time.Duration(min(seconds, maxWait.Seconds()) * float64(time.Second))
}
