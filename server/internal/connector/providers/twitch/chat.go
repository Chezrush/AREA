package twitch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// loginPattern is the name of a channel, the last part of its address.
var loginPattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,25}$`)

// maxSlowMode is the longest wait between two messages that a chat in slow mode
// can ask for.
const maxSlowMode = 120 * time.Second

// DropError is the documented code of Twitch for a message that it accepted and
// did not post.
type DropError struct{ Code string }

func (e DropError) Error() string { return "twitch: message dropped: " + e.Code }

// dropReasons holds every documented code, except slow_mode, which is retried.
var dropReasons = map[string]string{
	"msg_duplicate":         "Twitch dropped the message: the same one was sent less than 30 seconds ago.",
	"user_banned":           "Twitch dropped the message: this account is banned from the chat.",
	"user_warned":           "Twitch dropped the message: this account has a warning to acknowledge in the chat.",
	"user_timed_out":        "Twitch dropped the message: this account is timed out in the chat.",
	"emote_only_mode":       "Twitch dropped the message: this chat only takes emotes.",
	"followers_only_mode":   "Twitch dropped the message: only the followers of this channel may chat.",
	"subs_only_mode":        "Twitch dropped the message: only the subscribers of this channel may chat.",
	"unique_mode":           "Twitch dropped the message: this chat refuses a message that was already posted.",
	"verified_account":      "Twitch dropped the message: this chat asks for a verified account.",
	"channel_settings":      "Twitch dropped the message: the moderation settings of the channel refuse it.",
	"automod_held":          "Twitch holds the message for a review by the moderators.",
	"msg_rejected":          "Twitch dropped the message: it could not be sent.",
	"msg_bad_characters":    "Twitch dropped the message: too many of its characters cannot be processed.",
	"banned_email_alias":    "Twitch dropped the message: the email address of this account is banned from the channel.",
	"banned_phone_alias":    "Twitch dropped the message: the phone number of this account is banned from the channel.",
	"verified_phone_number": "Twitch dropped the message: this chat asks for a verified phone number.",
	"channel_suspended":     "Twitch dropped the message: the channel does not exist or is suspended.",
}

// SendChatMessage posts a message in the chat of a channel, in the name of the
// user. It takes no idempotency key: Twitch has none.
func SendChatMessage(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	channel, _ := call.Params["channel"].(string)
	if !loginPattern.MatchString(channel) {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A channel is given by the name in its address.")
	}
	message, _ := call.Params["message"].(string)
	s, err := open(ctx, call, "user:write:chat")
	if err != nil {
		return nil, err
	}
	broadcaster, err := s.userID(ctx, strings.ToLower(channel))
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{"broadcaster_id": broadcaster, "sender_id": s.UserID, "message": message})
	if err != nil {
		return nil, fmt.Errorf("twitch: encode the message: %w", err)
	}
	var answer struct {
		Data []struct {
			MessageID string `json:"message_id"`
			IsSent    *bool  `json:"is_sent"`
			Drop      struct {
				Code string `json:"code"`
			} `json:"drop_reason"`
		} `json:"data"`
	}
	status, err := s.send(ctx, http.MethodPost, "/chat/messages", payload, &answer)
	// The message is posted once Twitch accepts it: an unreadable answer must not
	// fail the step, which could then post it again.
	if status < 200 || status >= 300 {
		return nil, err
	}
	outputs := map[string]any{}
	if err != nil || len(answer.Data) == 0 {
		return outputs, nil //nolint:nilerr // the message was accepted, see above
	}
	sent := answer.Data[0]
	if sent.IsSent != nil && !*sent.IsSent {
		return nil, dropped(sent.Drop.Code)
	}
	if sent.MessageID != "" {
		outputs["message_id"] = sent.MessageID
	}
	return outputs, nil
}

// dropped is the error of a message that Twitch did not post.
func dropped(code string) error {
	// The message was not posted, and a slow chat takes it later.
	if code == "slow_mode" {
		return catalog.RateLimitedError{RetryAfter: maxSlowMode}
	}
	reason, known := dropReasons[code]
	if !known {
		// A text that is not documented stays out of the logs.
		code, reason = "unlisted", "Twitch dropped the message."
	}
	return apperr.Wrap(apperr.ProviderRejected, DropError{code}, reason)
}

// userID finds the id of a user by login.
func (s session) userID(ctx context.Context, login string) (string, error) {
	var found struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if _, err := s.send(ctx, http.MethodGet, "/users?"+url.Values{"login": {login}}.Encode(), nil, &found); err != nil {
		return "", err
	}
	if len(found.Data) == 0 || found.Data[0].ID == "" {
		return "", apperr.New(apperr.ProviderRejected, "Twitch has no channel of this name.")
	}
	return found.Data[0].ID, nil
}
