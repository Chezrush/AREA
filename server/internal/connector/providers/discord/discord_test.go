package discord_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	webhookToken = "s3cret-webhook-token"
	webhookURL   = "https://discord.com/api/webhooks/123456/" + webhookToken
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: discord.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	provider := built.GetProviders()[0]
	if provider.GetId() != "discord" || provider.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Fatalf("provider = %v", provider)
	}
}

func TestAccount(t *testing.T) {
	f := &fake{status: http.StatusOK, body: `{"id":"42","username":"ada","global_name":"Ada"}`}
	account, err := discord.Account(context.Background(), f.client(t), "access")
	if err != nil {
		t.Fatal(err)
	}
	if want := (catalog.Account{ID: "42", Label: "Ada"}); account != want {
		t.Errorf("account = %+v, want %+v", account, want)
	}
	if got := f.received()[0]; got.path != "/api/v10/users/@me" || got.authorization != "Bearer access" {
		t.Errorf("request = %+v", got)
	}
}

func TestAccountFailures(t *testing.T) {
	for name, f := range map[string]*fake{
		"revoked token": {status: http.StatusUnauthorized, body: `{"message":"401: Unauthorized"}`},
		"refused":       {status: http.StatusForbidden},
		"no id":         {status: http.StatusOK, body: `{}`},
		"not JSON":      {status: http.StatusOK, body: `<html>`},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := discord.Account(context.Background(), f.client(t), "access"); err == nil {
				t.Error("no error")
			}
		})
	}
}

func extra(webhook any) func(string) any {
	return func(key string) any {
		if key == "webhook" {
			return webhook
		}
		return nil
	}
}

func TestSecret(t *testing.T) {
	for _, raw := range []string{
		webhookURL,
		"https://discordapp.com/api/v10/webhooks/1/a-B_9",
	} {
		got, err := discord.Secret(extra(map[string]any{"url": raw}))
		if err != nil || got != raw {
			t.Errorf("Secret(%q) = %q, %v", raw, got, err)
		}
	}
}

func TestSecretRefusals(t *testing.T) {
	for name, webhook := range map[string]any{
		"no webhook":        nil,
		"no url":            map[string]any{"id": "1"},
		"not https":         map[string]any{"url": "http://discord.com/api/webhooks/1/" + webhookToken},
		"other host":        map[string]any{"url": "https://discord.com.example.org/api/webhooks/1/" + webhookToken},
		"port":              map[string]any{"url": "https://discord.com:8443/api/webhooks/1/" + webhookToken},
		"user info":         map[string]any{"url": "https://a@discord.com/api/webhooks/1/" + webhookToken},
		"query":             map[string]any{"url": webhookURL + "?thread_id=1"},
		"fragment":          map[string]any{"url": webhookURL + "#x"},
		"other route":       map[string]any{"url": "https://discord.com/api/users/@me"},
		"dot segments":      map[string]any{"url": "https://discord.com/api/webhooks/1/../../users/" + webhookToken},
		"encoded separator": map[string]any{"url": "https://discord.com/api/webhooks/1/a%2Fb"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := discord.Secret(extra(webhook))
			if err == nil || got != "" {
				t.Fatalf("Secret = %q, %v", got, err)
			}
			if strings.Contains(err.Error(), webhookToken) {
				t.Errorf("the error quotes the secret: %v", err)
			}
		})
	}
}

func send(client *http.Client, secret string) (map[string]any, error) {
	return discord.SendMessage(context.Background(), catalog.Call{
		Client: client, Secret: secret, Params: map[string]any{"message": "hello @everyone"},
	}, "run:node")
}

func TestSendMessage(t *testing.T) {
	f := &fake{status: http.StatusOK, body: `{"id":"900","channel_id":"800"}`}
	outputs, err := send(f.client(t), webhookURL)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"message_id": "900", "channel_id": "800"}, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	want := []request{{
		method: http.MethodPost, path: "/api/webhooks/123456/" + webhookToken, query: "wait=true",
		body: `{"allowed_mentions":{"parse":[]},"content":"hello @everyone"}`,
	}}
	if diff := cmp.Diff(want, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestSendMessageMention(t *testing.T) {
	const hostile = "@everyone @here <@123> <@&456> a@b @@here"
	broken := strings.ReplaceAll(hostile, "@", "@\u200b")
	long := strings.Repeat("é", 2000)
	for name, test := range map[string]struct {
		message string
		mention any
		content string
		parse   []string
	}{
		"left out":      {hostile, nil, hostile, []string{}},
		"false":         {hostile, false, hostile, []string{}},
		"true":          {"listening", true, "@here listening", []string{"everyone"}},
		"hostile":       {hostile, true, "@here " + broken, []string{"everyone"}},
		"too long":      {long, true, "@here " + strings.Repeat("é", 1994), []string{"everyone"}},
		"not a boolean": {"@here", "true", "@here", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{status: http.StatusOK, body: `{"id":"1","channel_id":"2"}`}
			params := map[string]any{"message": test.message}
			if test.mention != nil {
				params["mention_here"] = test.mention
			}
			call := catalog.Call{Client: f.client(t), Secret: webhookURL, Params: params}
			if _, err := discord.SendMessage(context.Background(), call, "run:node"); err != nil {
				t.Fatal(err)
			}
			var sent struct {
				Content string `json:"content"`
				Allowed struct {
					Parse []string `json:"parse"`
				} `json:"allowed_mentions"`
			}
			if err := json.Unmarshal([]byte(f.received()[0].body), &sent); err != nil {
				t.Fatal(err)
			}
			if sent.Content != test.content {
				t.Errorf("content = %q, want %q", sent.Content, test.content)
			}
			if diff := cmp.Diff(test.parse, sent.Allowed.Parse); diff != "" {
				t.Errorf("parse (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSendMessageAcceptedWithoutReadableAnswer(t *testing.T) {
	f := &fake{status: http.StatusNoContent}
	outputs, err := send(f.client(t), webhookURL)
	if err != nil {
		t.Fatalf("an accepted message must not fail: %v", err)
	}
	if len(outputs) != 0 {
		t.Errorf("outputs = %v, want no key without a value", outputs)
	}
}

func TestSendMessageFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	rejected := func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) }
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			var limited catalog.RateLimitedError
			return errors.As(err, &limited) && limited.RetryAfter == want
		}
	}
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"deleted webhook": {&fake{status: http.StatusNotFound, body: `{"code":10015}`}, rejected},
		"revoked token":   {&fake{status: http.StatusUnauthorized, body: `{"code":50027}`}, rejected},
		"refused":         {&fake{status: http.StatusForbidden}, code(apperr.ProviderRejected)},
		"bad message":     {&fake{status: http.StatusBadRequest}, code(apperr.ProviderRejected)},
		"redirect": {
			&fake{status: http.StatusTemporaryRedirect, header: map[string]string{"Location": "https://example.org/"}},
			code(apperr.ProviderRejected),
		},
		"outage": {&fake{status: http.StatusBadGateway}, code(apperr.ProviderUnavailable)},
		"rate limit in header": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "7"}},
			waits(7 * time.Second),
		},
		"rate limit in body": {
			&fake{status: http.StatusTooManyRequests, body: `{"retry_after":1.5}`},
			waits(1500 * time.Millisecond),
		},
		"rate limit without delay": {&fake{status: http.StatusTooManyRequests}, waits(5 * time.Second)},
		"endless rate limit": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "1e300"}},
			waits(24 * time.Hour),
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := send(test.fake.client(t), webhookURL)
			if err == nil || !test.want(err) {
				t.Fatalf("error = %v", err)
			}
			if strings.Contains(err.Error(), webhookToken) {
				t.Errorf("the error quotes the secret: %v", err)
			}
		})
	}
}

func TestSendMessageWithoutWebhook(t *testing.T) {
	for _, secret := range []string{"", "https://example.org/api/webhooks/1/a"} {
		f := &fake{status: http.StatusOK}
		if _, err := send(f.client(t), secret); !errors.Is(err, catalog.ErrTokenRejected) {
			t.Errorf("secret %q: error = %v", secret, err)
		}
		if len(f.received()) != 0 {
			t.Errorf("secret %q: a request was sent", secret)
		}
	}
}

type failing struct{}

func (failing) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection reset")
}

func TestSendMessageNetworkFailureKeepsTheSecret(t *testing.T) {
	_, err := send(&http.Client{Transport: failing{}}, webhookURL)
	if apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Fatalf("error = %v", err)
	}
	if !strings.Contains(err.Error(), "connection reset") || strings.Contains(err.Error(), webhookToken) {
		t.Errorf("error = %v", err)
	}
}
