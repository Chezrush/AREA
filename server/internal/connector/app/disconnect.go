package app

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Disconnect deletes a connection of the user with its tokens, and returns. The
// access is then withdrawn at the provider without the caller, who would otherwise
// be told of a failure once everything is deleted. In this order, a provider that
// fails never keeps a token in the database, and two calls never revoke twice. A
// crash in between leaves an access that the product cannot use any more, and that
// the provider still accepts.
func (c *Connections) Disconnect(ctx context.Context, userID uuid.UUID, connectionID string) error {
	notFound := apperr.New(apperr.ConnectionNotFound, "No such connection.")
	id, err := uuid.Parse(connectionID)
	if err != nil {
		return notFound
	}
	providerID, stored, err := c.store.DeleteConnection(ctx, userID, id)
	if errors.Is(err, ErrNotFound) {
		return notFound
	}
	if err != nil {
		return err
	}
	detached := context.WithoutCancel(ctx)
	c.lasting.Go(func() { c.revoke(detached, userID, providerID, stored) })
	return nil
}

// revoke only logs a failure, by its kind: its text may quote a token.
func (c *Connections) revoke(ctx context.Context, userID uuid.UUID, providerID string, stored Stored) {
	log := c.logger.With(slog.String("provider", providerID), slog.String("user_id", userID.String()))
	p := c.providers[providerID]
	if p.revoke == nil {
		log.InfoContext(ctx, "connection deleted, the provider has no revocation")
		return
	}
	access, err := c.openAll(stored)
	if err != nil {
		log.ErrorContext(ctx, "the tokens of a deleted connection cannot be read: they are not revoked", slog.Any("error", err))
		return
	}
	access.Client, access.ClientID, access.ClientSecret = c.client, p.config.ClientID, p.config.ClientSecret
	ctx, cancel := context.WithTimeout(ctx, c.settings.RevokeTimeout)
	defer cancel()
	if err := p.revoke(ctx, access); err != nil {
		log.WarnContext(ctx, "connection deleted, but its revocation failed", describe(err))
		return
	}
	log.InfoContext(ctx, "connection deleted and revoked")
}

// openAll reads everything that the database held of a connection.
func (c *Connections) openAll(stored Stored) (catalog.Revocation, error) {
	var access catalog.Revocation
	for _, sealed := range []struct {
		value, aad []byte
		into       *string
	}{
		{stored.Tokens.Access, aad.AccessToken(stored.ConnectionID), &access.AccessToken},
		{stored.Tokens.Refresh, aad.RefreshToken(stored.ConnectionID), &access.RefreshToken},
		{stored.Tokens.Secret, aad.Secret(stored.ConnectionID), &access.Secret},
	} {
		if sealed.value == nil {
			continue
		}
		opened, err := c.envelope.Open(sealed.value, sealed.aad)
		if err != nil {
			return catalog.Revocation{}, err
		}
		*sealed.into = string(opened)
	}
	return access, nil
}
