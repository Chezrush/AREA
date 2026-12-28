package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// accessDenied is the error of RFC 6749 for a user who refuses.
const accessDenied = "access_denied"

// Start begins the authorization of a provider and returns where to send the
// browser of the user, who then comes back to back.
func (c *Connections) Start(ctx context.Context, userID uuid.UUID, providerID string, back Return) (string, error) {
	p, known := c.providers[providerID]
	if !known {
		return "", apperr.Invalid(apperr.Field{
			Pointer: "/serviceId", Code: apperr.ConnectionUnknownService,
			Message: "There is no service of this name to connect.",
		})
	}
	if !p.configured {
		return "", apperr.New(apperr.ProviderUnavailable, "The server is not registered at this service.")
	}
	returnURL, err := c.returnURL(back)
	if err != nil {
		return "", err
	}

	// The user has to grant the access after the end of the one they withdrew.
	c.revoking.wait(ctx, access{userID, providerID}, c.settings.RevokeTimeout)

	now := c.clock.Now()
	// Abandoned flows are removed here: no job is needed for them.
	if err := c.store.DeleteExpiredStates(ctx, now); err != nil {
		return "", err
	}
	token := crypto.NewToken()
	if returnURL != "" {
		token = appPrefix + token
	}
	state := State{
		ID:         uuid.NewV7(),
		Hash:       crypto.HashToken(token),
		UserID:     userID,
		ProviderID: providerID,
		ExpiresAt:  now.Add(c.settings.StateTTL),
		ReturnURL:  returnURL,
	}
	options := make([]oauth2.AuthCodeOption, 0, len(p.params)+1)
	for name, value := range p.params {
		options = append(options, oauth2.SetAuthURLParam(name, value))
	}
	if p.pkce {
		verifier := oauth2.GenerateVerifier()
		state.KeyID = c.envelope.KeyID()
		state.CodeVerifier = c.envelope.Seal([]byte(verifier), aad.CodeVerifier(state.ID))
		options = append(options, oauth2.S256ChallengeOption(verifier))
	}
	if err := c.store.CreateState(ctx, state); err != nil {
		return "", err
	}
	return p.config.AuthCodeURL(token, options...), nil
}

// Complete ends a flow with what the provider sent to the redirect URI, and
// returns the provider that is now connected.
func (c *Connections) Complete(ctx context.Context, userID uuid.UUID, stateToken, code, providerError string) (string, error) {
	invalidState := apperr.New(apperr.ConnectionInvalidState, "The authorization is unknown, already used or expired.")
	if stateToken == "" {
		return "", invalidState
	}
	state, err := c.store.ConsumeState(ctx, crypto.HashToken(stateToken), userID, c.clock.Now())
	if errors.Is(err, ErrNotFound) {
		return "", invalidState
	}
	if err != nil {
		return "", err
	}
	if err := c.refused(ctx, state, code, providerError); err != nil {
		return "", err
	}
	return c.exchange(ctx, state, code)
}

// refused is the error of an authorization that ended without a code.
func (c *Connections) refused(ctx context.Context, state State, code, providerError string) error {
	switch {
	case providerError == accessDenied:
		return apperr.New(apperr.ConnectionConsentRefused, "Access was refused.")
	case providerError != "" || code == "":
		c.logger.WarnContext(ctx, "authorization ended without a usable code",
			slog.String("provider", state.ProviderID), slog.String("user_id", state.UserID.String()))
		return exchangeFailed()
	}
	return nil
}

func exchangeFailed() error {
	return apperr.New(apperr.ConnectionExchangeFailed, "The service did not give access.")
}

// exchange turns the code of a consumed state into a connection of its user.
func (c *Connections) exchange(ctx context.Context, state State, code string) (string, error) {
	p, known := c.providers[state.ProviderID]
	log := c.logger.With(slog.String("provider", state.ProviderID), slog.String("user_id", state.UserID.String()))
	failed := exchangeFailed()
	if !known || !p.configured {
		log.WarnContext(ctx, "the provider of an authorization is no longer registered")
		return "", failed
	}

	// This flow may have started before the revocation.
	c.revoking.wait(ctx, access{state.UserID, state.ProviderID}, c.settings.RevokeTimeout)

	var options []oauth2.AuthCodeOption
	if state.CodeVerifier != nil {
		verifier, err := c.envelope.Open(state.CodeVerifier, aad.CodeVerifier(state.ID))
		if err != nil {
			return "", err
		}
		options = append(options, oauth2.VerifierOption(string(verifier)))
	}
	token, err := p.config.Exchange(c.withClient(ctx), code, options...)
	if err != nil {
		log.WarnContext(ctx, "code exchange failed", describe(err))
		return "", failed
	}

	var account catalog.Account
	if p.account != nil {
		if account, err = p.account(ctx, c.client, token.AccessToken); err != nil {
			log.WarnContext(ctx, "reading the account failed", describe(err))
			return "", failed
		}
	}
	var secret string
	if p.secret != nil {
		// The error is not logged: it may quote the secret.
		if secret, err = p.secret(token.Extra); err != nil {
			log.WarnContext(ctx, "reading the secret of the connection failed")
			return "", failed
		}
	}
	err = c.store.SaveConnection(ctx, Connection{
		ID:           uuid.NewV7(),
		UserID:       state.UserID,
		ProviderID:   state.ProviderID,
		AccountID:    account.ID,
		AccountLabel: account.Label,
		Scopes:       granted(token, p.config.Scopes),
	}, c.clock.Now(), func(connectionID uuid.UUID) Tokens {
		tokens := c.seal(connectionID, token)
		if secret != "" {
			tokens.Secret = c.envelope.Seal([]byte(secret), aad.Secret(connectionID))
		}
		return tokens
	})
	if err != nil {
		return "", err
	}
	return state.ProviderID, nil
}

// granted lists the scopes that the answer names, or else the requested ones,
// which RFC 6749 says are granted when it names none. GitHub separates them
// with commas.
func granted(token *oauth2.Token, requested []string) []string {
	named, _ := token.Extra("scope").(string)
	scopes := strings.FieldsFunc(named, func(r rune) bool { return r == ' ' || r == ',' })
	if len(scopes) == 0 {
		return requested
	}
	return scopes
}
