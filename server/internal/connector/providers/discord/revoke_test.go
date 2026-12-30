package discord_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
)

const revokedWebhook = "https://discord.com/api/webhooks/1/webhook-secret"

func TestRevoke(t *testing.T) {
	f := &fake{status: http.StatusNoContent}
	access := catalog.Revocation{
		Client: f.client(t), ClientID: "id", ClientSecret: "client-secret",
		AccessToken: "access", RefreshToken: "refresh", Secret: revokedWebhook,
	}
	if err := discord.Revoke(t.Context(), access); err != nil {
		t.Fatal(err)
	}
	got := f.received()
	if len(got) != 2 {
		t.Fatalf("requests = %+v", got)
	}
	if got[0].method != http.MethodDelete || got[0].path != "/api/webhooks/1/webhook-secret" || got[0].authorization != "" {
		t.Errorf("webhook: %+v", got[0])
	}
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("id:client-secret"))
	if got[1].method != http.MethodPost || got[1].path != "/api/oauth2/token/revoke" || got[1].authorization != basic || got[1].body != "token=refresh" {
		t.Errorf("token: %+v", got[1])
	}
}

// One refusal does not stop the other request, and no error quotes the webhook.
func TestRevokeFailures(t *testing.T) {
	f := &fake{status: http.StatusNotFound}
	access := catalog.Revocation{Client: f.client(t), AccessToken: "access", Secret: revokedWebhook}
	var status catalog.StatusError
	if err := discord.Revoke(t.Context(), access); !errors.As(err, &status) || status != http.StatusNotFound || len(f.received()) != 2 {
		t.Errorf("refused: %v, %d requests", err, len(f.received()))
	}

	access.Client = &http.Client{Transport: broken{}}
	if err := discord.Revoke(t.Context(), access); err == nil || strings.Contains(err.Error(), "webhook-secret") {
		t.Errorf("unreachable: %v", err)
	}

	// Only a webhook of Discord is ever called.
	elsewhere := &fake{status: http.StatusNoContent}
	access.Client, access.Secret = elsewhere.client(t), "https://evil.example/api/webhooks/1/a"
	if err := discord.Revoke(t.Context(), access); !errors.Is(err, catalog.ErrNothingToRevoke) || len(elsewhere.received()) != 1 {
		t.Errorf("foreign webhook: %v, %+v", err, elsewhere.received())
	}
}

type broken struct{}

func (broken) RoundTrip(*http.Request) (*http.Response, error) { return nil, errors.New("no route") }
