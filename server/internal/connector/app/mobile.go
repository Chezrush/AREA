package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

const (
	// appPrefix marks the states of the app, so that one which is not valid any
	// more still leads back to the app. It gives no right.
	appPrefix = "app."
	// ticketTTL is how long the app has to finish a flow that came back to it.
	ticketTTL = 2 * time.Minute
	// maxCodeBytes bounds what the redirect URI, which anyone can call, stores.
	maxCodeBytes = 4096
)

// Return says where the browser goes after an authorization.
type Return struct {
	// ToApp: a link of the mobile app. False: the web client.
	ToApp bool
	// URL is one of Settings.ReturnURLs. Empty: the first.
	URL string
}

// returnURL is the link of the app, or "" for the web client. Only an exact match
// is accepted: a link that only looks alike could open the app of someone else.
func (c *Connections) returnURL(back Return) (string, error) {
	switch {
	case !back.ToApp && back.URL == "":
		return "", nil
	case back.ToApp && back.URL == "":
		return c.settings.ReturnURLs[0], nil
	case back.ToApp && slices.Contains(c.settings.ReturnURLs, back.URL):
		return back.URL, nil
	}
	return "", apperr.Invalid(apperr.Field{
		Pointer: "/returnTo", Code: apperr.ConnectionUnknownReturn,
		Message: "The app is not registered with this link.",
	})
}

// ReturnToApp takes what the provider sent to the redirect URI and returns the
// link that opens the app, or "" when the app did not start this flow.
//
// It connects nothing. The browser has no session, and the state only proves who
// started the flow, not who granted the access: with it alone, someone could
// send their own authorization URL and have the account of the reader connected
// to theirs. The link therefore carries a new secret, the ticket, to the device of
// the browser, and Finish asks for the session of the app.
//
// This holds as long as the link opens our app. Any app can claim a custom scheme:
// a hostile one on that device can hand the ticket to whoever started the flow,
// whose session then finishes it with the account of the reader. Only a verified
// https link prevents it, which production has to use (Settings.ReturnURLs).
func (c *Connections) ReturnToApp(ctx context.Context, stateToken, code, providerError string) (string, error) {
	if !strings.HasPrefix(stateToken, appPrefix) {
		return "", nil
	}
	now := c.clock.Now()
	state, err := c.store.TakeAppState(ctx, crypto.HashToken(stateToken), now)
	if errors.Is(err, ErrNotFound) {
		return appLink(c.settings.ReturnURLs[0], "error", string(apperr.ConnectionInvalidState))
	}
	if err != nil {
		return "", err
	}
	if len(code) > maxCodeBytes {
		code = ""
	}
	if err := c.refused(ctx, state, code, providerError); err != nil {
		return appLink(state.ReturnURL, "error", string(apperr.From(err).Code))
	}
	ticket := crypto.NewToken()
	state.Hash = crypto.HashToken(ticket)
	state.KeyID = c.envelope.KeyID()
	state.Code = c.envelope.Seal([]byte(code), aad.Code(state.ID))
	state.ExpiresAt = now.Add(ticketTTL)
	if err := c.store.CreateState(ctx, state); err != nil {
		return "", err
	}
	return appLink(state.ReturnURL, "ticket", ticket)
}

// Finish ends a flow of the app for the user of its session, and returns the
// provider that is now connected.
func (c *Connections) Finish(ctx context.Context, userID uuid.UUID, ticket string) (string, error) {
	state, err := c.store.ConsumeTicket(ctx, crypto.HashToken(ticket), userID, c.clock.Now())
	if errors.Is(err, ErrNotFound) {
		return "", apperr.New(apperr.ConnectionInvalidState, "The authorization is unknown, already used or expired.")
	}
	if err != nil {
		return "", err
	}
	code, err := c.envelope.Open(state.Code, aad.Code(state.ID))
	if err != nil {
		return "", err
	}
	return c.exchange(ctx, state, string(code))
}

// appLink adds a parameter to a link of the app.
func appLink(link, name, value string) (string, error) {
	u, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("link of the app: %w", err)
	}
	u.RawQuery = url.Values{name: {value}}.Encode()
	return u.String(), nil
}
