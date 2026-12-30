package app_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// back is what the provider sends to the redirect URI: it returns the parameters
// of the link, which must open the app at address.
func (f *fixture) back(t *testing.T, address, state, code, providerError string) url.Values {
	t.Helper()
	link, err := f.connections.ReturnToApp(context.Background(), state, code, providerError)
	if err != nil {
		t.Fatalf("ReturnToApp(): %v", err)
	}
	opened, query, _ := strings.Cut(link, "?")
	values, err := url.ParseQuery(query)
	if err != nil || opened != address || len(values) != 1 {
		t.Fatalf("link %q, want %s with one parameter", link, address)
	}
	return values
}

func (f *fixture) wantInvalidLink(t *testing.T, state string) {
	t.Helper()
	if got := f.back(t, appLink, state, "good-code", "").Get("error"); got != "connection.invalid_state" {
		t.Errorf("error %q", got)
	}
}

func TestConnectingFromTheApp(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	state := f.startFrom(t, "fake", app.Return{ToApp: true}).Get("state")

	// The session of a browser cannot end it: the app does.
	_, err := f.connections.Complete(ctx, f.user, state, "good-code", "")
	wantCode(t, err, apperr.ConnectionInvalidState)

	ticket := f.back(t, appLink, state, "good-code", "").Get("ticket")
	if ticket == "" || ticket == state || len(f.list(t)) != 0 {
		t.Fatalf("ticket %q, connections %+v", ticket, f.list(t))
	}
	var stored string
	if err := f.pool.QueryRow(ctx, "SELECT oauth_states::text || encode(code, 'escape') FROM oauth_states").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "good-code") || strings.Contains(stored, ticket) {
		t.Errorf("the database holds a secret in clear: %s", stored)
	}
	// The second callback finds no state: the first one replaced it by the ticket.
	f.wantInvalidLink(t, state)
	// Who started the flow knows its state, and still cannot do without the ticket.
	_, err = f.connections.Finish(ctx, f.user, state)
	wantCode(t, err, apperr.ConnectionInvalidState)

	providerID, err := f.connections.Finish(ctx, f.user, ticket)
	if err != nil || providerID != "fake" {
		t.Fatalf("Finish() = %q, %v", providerID, err)
	}
	if got := f.list(t); len(got) != 1 || got[0].ProviderID != "fake" || f.token(t) != "access-1" {
		t.Errorf("connections: %+v", got)
	}
	_, err = f.connections.Finish(ctx, f.user, ticket)
	wantCode(t, err, apperr.ConnectionInvalidState)
}

// Someone sends the authorization URL of their own flow: the account that the
// reader grants must not be connected to them, nor their flow end for the reader.
func TestTheTicketOfSomeoneElse(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	reader := uuid.NewV7()
	state := f.startFrom(t, "fake", app.Return{ToApp: true}).Get("state")
	ticket := f.back(t, appLink, state, "good-code", "").Get("ticket")
	_, err := f.connections.Finish(ctx, reader, ticket)
	wantCode(t, err, apperr.ConnectionInvalidState)
	if len(f.list(t)) != 0 {
		t.Error("the account was connected")
	}
	if list, _, err := f.connections.List(ctx, reader, "", 0, ""); err != nil || len(list) != 0 {
		t.Errorf("connections of the reader: %+v, %v", list, err)
	}
}

func TestExpiredFlowsOfTheApp(t *testing.T) {
	f := newFixture(t)
	state := f.startFrom(t, "fake", app.Return{ToApp: true}).Get("state")
	f.clock.Advance(10 * time.Minute)
	f.wantInvalidLink(t, state)

	state = f.startFrom(t, "fake", app.Return{ToApp: true}).Get("state")
	ticket := f.back(t, appLink, state, "good-code", "").Get("ticket")
	f.clock.Advance(2 * time.Minute)
	_, err := f.connections.Finish(context.Background(), f.user, ticket)
	wantCode(t, err, apperr.ConnectionInvalidState)
}

func TestRefusedAuthorizationsOfTheApp(t *testing.T) {
	for name, test := range map[string]struct{ code, providerError, want string }{
		"the user refuses":   {providerError: "access_denied", want: "connection.consent_refused"},
		"the provider fails": {providerError: "server_error", want: "connection.exchange_failed"},
		"no code":            {want: "connection.exchange_failed"},
		"an endless code":    {code: strings.Repeat("c", 4097), want: "connection.exchange_failed"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			// The link of the flow is used, not the default one.
			state := f.startFrom(t, "fake", app.Return{ToApp: true, URL: "area-preview://services"}).Get("state")
			if got := f.back(t, "area-preview://services", state, test.code, test.providerError).Get("error"); got != test.want {
				t.Errorf("error %q, want %q", got, test.want)
			}
			f.wantInvalidLink(t, state)
		})
	}

	// The code is only checked at the provider when the app finishes.
	f := newFixture(t)
	state := f.startFrom(t, "fake", app.Return{ToApp: true}).Get("state")
	ticket := f.back(t, appLink, state, "stolen-code", "").Get("ticket")
	_, err := f.connections.Finish(context.Background(), f.user, ticket)
	wantCode(t, err, apperr.ConnectionExchangeFailed)
}

func TestTheLinksOfTheApp(t *testing.T) {
	f := newFixture(t)
	for _, back := range []app.Return{
		{ToApp: true, URL: "area://services/"},
		{ToApp: true, URL: "area://services?next=evil"},
		{ToApp: true, URL: "area://services.evil"},
		{ToApp: true, URL: "AREA://services"},
		{ToApp: true, URL: "area:services"},
		{ToApp: true, URL: "https://evil.example/services"},
		{URL: appLink},
	} {
		_, err := f.connections.Start(context.Background(), f.user, "fake", back)
		var invalid *apperr.Error
		if !errors.As(err, &invalid) || len(invalid.Fields) != 1 || invalid.Fields[0].Code != apperr.ConnectionUnknownReturn || invalid.Fields[0].Pointer != "/returnTo" {
			t.Errorf("%+v: %v", back, err)
		}
	}
}

// A state of the web client goes on as before.
func TestTheWebFlowIsNotOfTheApp(t *testing.T) {
	f := newFixture(t)
	state := f.start(t, "fake").Get("state")
	if link, err := f.connections.ReturnToApp(context.Background(), state, "good-code", ""); err != nil || link != "" {
		t.Errorf("ReturnToApp() = %q, %v", link, err)
	}
	if _, err := f.connections.Complete(context.Background(), f.user, state, "good-code", ""); err != nil {
		t.Errorf("Complete(): %v", err)
	}
}
