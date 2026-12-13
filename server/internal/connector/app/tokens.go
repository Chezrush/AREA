package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/Chezrush/AREA/server/internal/connector/store/aad"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// invalidGrant is the error of RFC 6749 for a refresh token that is no longer
// accepted: only the user can fix it.
const invalidGrant = "invalid_grant"

// AccessToken returns a usable access token of the connection of userID to a
// provider, and refreshes it first when it is about to expire.
func (c *Connections) AccessToken(ctx context.Context, userID uuid.UUID, providerID string) (string, error) {
	stored, err := c.store.Tokens(ctx, userID, providerID)
	switch {
	case errors.Is(err, ErrNotFound):
		return "", apperr.New(apperr.ConnectionNotFound, "The service is not connected.")
	case err != nil:
		return "", err
	case stored.Status == StatusNeedsReauth:
		return "", needsReauth()
	case c.fresh(stored.Tokens.ExpiresAt):
		return c.openAccess(stored)
	}

	// A provider may replace the refresh token when it is used: once it is sent,
	// the answer has to be stored even if the caller gives up.
	// One ProviderTimeout to wait for another refresh, one for this one.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*c.settings.ProviderTimeout)
	defer cancel()
	var token string
	var lost bool
	err = c.store.Refresh(ctx, userID, providerID, c.clock.Now(), func(current Stored) (Update, error) {
		var update Update
		var err error
		token, update, err = c.refresh(ctx, providerID, current)
		lost = update.NeedsReauth || current.Status == StatusNeedsReauth
		return update, err
	})
	switch {
	case errors.Is(err, ErrNotFound):
		return "", apperr.New(apperr.ConnectionNotFound, "The service is not connected.")
	case err != nil:
		return "", err
	case lost:
		return "", needsReauth()
	}
	return token, nil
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
		return "", Update{NeedsReauth: true}, nil
	}

	unavailable := apperr.New(apperr.ProviderUnavailable, "The service cannot renew the access for now.")
	p, known := c.providers[providerID]
	if !known || !p.configured {
		return "", Update{}, unavailable
	}
	refreshToken, err := c.envelope.Open(current.Tokens.Refresh, aad.RefreshToken(current.ConnectionID))
	if err != nil {
		return "", Update{}, err
	}
	// The deadline of the call starts once the connection is held.
	call, cancel := context.WithTimeout(ctx, c.settings.ProviderTimeout)
	defer cancel()
	token, err := p.config.TokenSource(c.withClient(call), &oauth2.Token{RefreshToken: string(refreshToken)}).Token()
	if err != nil {
		c.logger.WarnContext(ctx, "token refresh failed",
			slog.String("provider", providerID), slog.String("connection_id", current.ConnectionID.String()), describe(err))
		var refused *oauth2.RetrieveError
		if errors.As(err, &refused) {
			if refused.ErrorCode == invalidGrant {
				return "", Update{NeedsReauth: true}, nil
			}
			if refused.Response != nil && refused.Response.StatusCode == http.StatusTooManyRequests {
				return "", Update{}, apperr.New(apperr.ProviderRateLimited, "The service refuses more requests for now.")
			}
		}
		// An outage or a wrong client registration must not ask every user to
		// authorize again.
		return "", Update{}, unavailable
	}
	sealed := c.seal(current.ConnectionID, token)
	return token.AccessToken, Update{Tokens: &sealed}, nil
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

func needsReauth() error {
	return apperr.New(apperr.ConnectionNeedsReauth, "The service has to be connected again.")
}
