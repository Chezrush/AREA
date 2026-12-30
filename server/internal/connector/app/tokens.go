package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// The errors of a token endpoint for a refresh token that is no longer accepted,
// which only the user can fix: the one of RFC 6749, the one that GitHub documents
// instead ("Authorizing OAuth apps"), and the one of Microsoft when the user has
// to sign in again. Twitch names no error code ("Refreshing Access Tokens"): it
// gives this message with a 400, or a 401.
const (
	invalidGrant        = "invalid_grant"
	badRefreshToken     = "bad_refresh_token"
	interactionRequired = "interaction_required"
	invalidRefreshToken = "Invalid refresh token"
)

const (
	// defaultRetryAfter is the wait after a rate limit whose provider names none,
	// and maxRetryAfter the longest one believed.
	defaultRetryAfter = time.Minute
	maxRetryAfter     = 24 * time.Hour
)

// AccessToken returns a usable access token of the connection of userID to a
// provider, and refreshes it first when it is about to expire.
func (c *Connections) AccessToken(ctx context.Context, userID uuid.UUID, providerID string) (string, error) {
	_, token, err := c.usable(ctx, userID, providerID, "")
	return token, err
}

// usable is AccessToken that also returns the state of the connection the token
// comes from. A connectionID that is not empty must name that connection.
func (c *Connections) usable(ctx context.Context, userID uuid.UUID, providerID, connectionID string) (Stored, string, error) {
	stored, err := c.store.Tokens(ctx, userID, providerID)
	switch {
	case errors.Is(err, ErrNotFound):
		return Stored{}, "", notConnected()
	case err != nil:
		return Stored{}, "", err
	case connectionID != "" && !sameID(connectionID, stored.ConnectionID):
		return Stored{}, "", notConnected()
	case stored.Status == StatusNeedsReauth:
		return Stored{}, "", needsReauth()
	case c.fresh(stored.Tokens.ExpiresAt):
		token, err := c.openAccess(stored)
		return stored, token, err
	}

	return c.renewed(ctx, userID, providerID, func(ctx context.Context, current Stored) (string, Update, error) {
		return c.refresh(ctx, providerID, current)
	})
}

// replacement is a token to use instead of the one of refused, which the provider
// no longer accepts although it has not expired. The token is refreshed once,
// whoever asks: a call that was refused the same one takes the new one.
func (c *Connections) replacement(ctx context.Context, userID uuid.UUID, providerID string, refused Stored) (Stored, string, error) {
	return c.renewed(ctx, userID, providerID, func(ctx context.Context, current Stored) (string, Update, error) {
		switch {
		case current.Status == StatusNeedsReauth:
			return "", Update{}, nil
		case current.ConnectionID != refused.ConnectionID || current.AccountID != refused.AccountID:
			// The call was prepared for another account: only its caller can start it again.
			return "", Update{}, renewedMeanwhile()
		case !bytes.Equal(current.Tokens.Access, refused.Tokens.Access):
			token, err := c.openAccess(current)
			return token, Update{}, err
		case current.Tokens.Refresh == nil:
			return "", Update{NeedsReauth: ReasonRevoked}, nil
		}
		return c.sendRefresh(ctx, providerID, current)
	})
}

// renewed runs refresh while no other call can, and returns the token it gives
// with the state of the connection the token comes from.
func (c *Connections) renewed(ctx context.Context, userID uuid.UUID, providerID string,
	refresh func(context.Context, Stored) (string, Update, error),
) (Stored, string, error) {
	var token string
	var used Stored
	var lost bool
	err := c.renew(ctx, userID, providerID, func(ctx context.Context, current Stored) (Update, error) {
		var update Update
		var err error
		token, update, err = refresh(ctx, current)
		lost = update.NeedsReauth != "" || current.Status == StatusNeedsReauth
		used = current
		if update.Tokens != nil {
			used.Tokens.Access = update.Tokens.Access
		}
		return update, err
	})
	switch {
	case errors.Is(err, ErrNotFound):
		return Stored{}, "", notConnected()
	case err != nil:
		return Stored{}, "", err
	case lost:
		return Stored{}, "", needsReauth()
	}
	return used, token, nil
}

// reject marks the connection of used as needing a new authorization, after the
// provider refused its access token and the one that replaced it. A connection that got another token in the
// meantime is left alone: the caller only has to try again.
func (c *Connections) reject(ctx context.Context, userID uuid.UUID, providerID string, used Stored) error {
	var replaced bool
	err := c.hold(context.WithoutCancel(ctx), userID, providerID, func(current Stored) (Update, error) {
		replaced = !bytes.Equal(current.Tokens.Access, used.Tokens.Access)
		if replaced {
			return Update{}, nil
		}
		return Update{NeedsReauth: ReasonRevoked}, nil
	})
	if err != nil {
		// The next call is refused the same way and marks it then.
		c.logger.ErrorContext(ctx, "marking the connection failed",
			slog.String("connection_id", used.ConnectionID.String()), slog.Any("error", err))
	}
	if replaced {
		return renewedMeanwhile()
	}
	return needsReauth()
}

// renew is hold for an update that sends a refresh token. The provider may replace
// it when it is used: once it is sent, the answer has to be stored even if the
// caller gives up. The caller therefore stops waiting when ctx ends, and the
// update goes on without it.
func (c *Connections) renew(ctx context.Context, userID uuid.UUID, providerID string, update func(context.Context, Stored) (Update, error)) error {
	if !c.lasting.enter() {
		return stopping()
	}
	done := c.lasting.run(ctx, "refresh", func(ctx context.Context) error {
		return c.hold(ctx, userID, providerID, func(current Stored) (Update, error) { return update(ctx, current) })
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return apperr.New(apperr.ProviderUnavailable, "The service did not renew the access in time.")
	}
}

// hold runs update while no other call can refresh the connection, after waiting
// at most one ProviderTimeout for it. The slot is taken before the database
// connection, so that a provider that hangs cannot use up the pool.
func (c *Connections) hold(ctx context.Context, userID uuid.UUID, providerID string, update func(Stored) (Update, error)) error {
	wait, cancel := context.WithTimeout(ctx, c.settings.ProviderTimeout)
	defer cancel()
	if p, known := c.providers[providerID]; known {
		select {
		case p.slots <- struct{}{}:
			defer func() { <-p.slots }()
		case <-wait.Done():
			c.logger.WarnContext(ctx, "too many refreshes are waiting for the provider", slog.String("provider", providerID))
			return apperr.New(apperr.ProviderUnavailable, "The service cannot renew the access for now.")
		}
	}
	return c.store.Refresh(wait, userID, providerID, c.clock.Now(), update)
}

func sameID(text string, id uuid.UUID) bool {
	parsed, err := uuid.Parse(text)
	return err == nil && parsed == id
}

// refresh decides what to do with a connection that nothing else is refreshing.
func (c *Connections) refresh(ctx context.Context, providerID string, current Stored) (string, Update, error) {
	// Another call may have refreshed or lost it while this one was waiting.
	if current.Status == StatusNeedsReauth {
		return "", Update{}, nil
	}
	if c.fresh(current.Tokens.ExpiresAt) {
		token, err := c.openAccess(current)
		return token, Update{}, err
	}
	if current.Tokens.Refresh == nil {
		if current.Tokens.ExpiresAt.After(c.clock.Now()) {
			token, err := c.openAccess(current)
			return token, Update{}, err
		}
		return "", Update{NeedsReauth: ReasonExpired}, nil
	}
	return c.sendRefresh(ctx, providerID, current)
}

// sendRefresh exchanges the refresh token of a connection that is held.
func (c *Connections) sendRefresh(ctx context.Context, providerID string, current Stored) (string, Update, error) {
	unavailable := apperr.New(apperr.ProviderUnavailable, "The service cannot renew the access for now.")
	p, known := c.providers[providerID]
	if !known || !p.configured {
		return "", Update{}, unavailable
	}
	// This refresh waited for another one: nothing is lost while its token is not sent.
	if c.lasting.isClosing() {
		return "", Update{}, stopping()
	}
	refreshToken, err := c.envelope.Open(current.Tokens.Refresh, aad.RefreshToken(current.ConnectionID))
	if err != nil {
		return "", Update{}, err
	}
	// The deadline starts once the connection is held: a call cut short could lose a rotated token.
	call, cancel := context.WithTimeout(ctx, c.settings.ProviderTimeout)
	defer cancel()
	token, err := p.config.TokenSource(c.withClient(call), &oauth2.Token{RefreshToken: string(refreshToken)}).Token()
	if err != nil {
		c.logger.WarnContext(ctx, "token refresh failed",
			slog.String("provider", providerID), slog.String("connection_id", current.ConnectionID.String()), describe(err))
		if refused, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
			if grantLost(refused) {
				return "", Update{NeedsReauth: ReasonRevoked}, nil
			}
			if refused.Response != nil && refused.Response.StatusCode == http.StatusTooManyRequests {
				limited := catalog.RateLimitedError{RetryAfter: c.retryAfter(refused.Response.Header)}
				return "", Update{}, apperr.Wrap(apperr.ProviderRateLimited, limited, "The service refuses more requests for now.")
			}
		}
		// An outage or a wrong client registration must not ask every user to
		// authorize again.
		return "", Update{}, unavailable
	}
	sealed := c.seal(current.ConnectionID, token)
	return token.AccessToken, Update{Tokens: &sealed}, nil
}

// grantLost tells a refresh token that is no longer accepted from an outage and
// from a wrong client registration, which RFC 6749 names invalid_client.
func grantLost(refused *oauth2.RetrieveError) bool {
	switch refused.ErrorCode {
	case invalidGrant, badRefreshToken, interactionRequired:
		return true
	case "", http.StatusText(http.StatusUnauthorized):
		if refused.Response != nil && refused.Response.StatusCode == http.StatusUnauthorized {
			return true
		}
	}
	var answer struct {
		Message string `json:"message"`
	}
	return json.Unmarshal(refused.Body, &answer) == nil && answer.Message == invalidRefreshToken
}

func (c *Connections) fresh(expiresAt time.Time) bool {
	return expiresAt.IsZero() || expiresAt.After(c.clock.Now().Add(c.settings.RefreshMargin))
}

func (c *Connections) openAccess(stored Stored) (string, error) {
	token, err := c.envelope.Open(stored.Tokens.Access, aad.AccessToken(stored.ConnectionID))
	return string(token), err
}

func (c *Connections) seal(connectionID uuid.UUID, token *oauth2.Token) Tokens {
	sealed := Tokens{
		KeyID:     c.envelope.KeyID(),
		Access:    c.envelope.Seal([]byte(token.AccessToken), aad.AccessToken(connectionID)),
		ExpiresAt: c.expiry(token),
	}
	if token.RefreshToken != "" {
		sealed.Refresh = c.envelope.Seal([]byte(token.RefreshToken), aad.RefreshToken(connectionID))
	}
	return sealed
}

// expiry is zero for a token that does not expire. It is counted on the clock of
// the service, which decides later whether the token is still fresh.
func (c *Connections) expiry(token *oauth2.Token) time.Time {
	if token.ExpiresIn > 0 {
		return c.clock.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	}
	return token.Expiry
}

func notConnected() error {
	return apperr.New(apperr.ConnectionNotFound, "The service is not connected.")
}

func renewedMeanwhile() error {
	return apperr.New(apperr.ProviderUnavailable, "The access to the service was renewed meanwhile.")
}

func stopping() error {
	return apperr.New(apperr.ProviderUnavailable, "The server is stopping.")
}

func needsReauth() error {
	return apperr.New(apperr.ConnectionNeedsReauth, "The service has to be connected again.")
}

// retryAfter reads the delay of a rate limit, in seconds or as a date (RFC 9110).
func (c *Connections) retryAfter(header http.Header) time.Duration {
	named := header.Get("Retry-After")
	wait := time.Duration(0)
	if seconds, err := strconv.ParseInt(named, 10, 32); err == nil {
		wait = time.Duration(seconds) * time.Second
	} else if at, err := http.ParseTime(named); err == nil {
		wait = at.Sub(c.clock.Now())
	}
	if wait <= 0 {
		return defaultRetryAfter
	}
	return min(wait, maxRetryAfter)
}
