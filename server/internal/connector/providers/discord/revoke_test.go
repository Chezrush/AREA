package discord_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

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
	// They are sent together, in any order.
	slices.SortFunc(got, func(a, b request) int { return strings.Compare(b.path, a.path) })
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

// Discord does not answer one of the requests: the other still has all its time.
func TestARevocationThatHangsDoesNotDelayTheOther(t *testing.T) {
	for _, hanging := range []string{"/api/webhooks/", "/api/oauth2/"} {
		f := &fake{status: http.StatusNoContent}
		client := f.client(t)
		client.Transport = hangs{prefix: hanging, next: client.Transport}
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		err := discord.Revoke(ctx, catalog.Revocation{Client: client, AccessToken: "access", Secret: revokedWebhook})
		cancel()
		if got := f.received(); !errors.Is(err, context.DeadlineExceeded) || len(got) != 1 || strings.HasPrefix(got[0].path, hanging) {
			t.Errorf("%s hangs: %v, received %+v", hanging, err, got)
		}
	}
}

type hangs struct {
	prefix string
	next   http.RoundTripper
}

func (h hangs) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasPrefix(req.URL.Path, h.prefix) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	return h.next.RoundTrip(req)
}

type broken struct{}

func (broken) RoundTrip(*http.Request) (*http.Response, error) { return nil, errors.New("no route") }
