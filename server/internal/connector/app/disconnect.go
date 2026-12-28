package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Disconnect deletes a connection of the user with its tokens, and returns. The
// access is then withdrawn at the provider without the caller, who would otherwise
// be told of a failure once everything is deleted. A new authorization of the
// provider waits for it: see revocations. In this order, a provider that
// fails never keeps a token in the database, and two calls never revoke twice. A
// crash in between leaves an access that the product cannot use any more, and that
// the provider still accepts.
func (c *Connections) Disconnect(ctx context.Context, userID uuid.UUID, connectionID string) error {
	notFound := apperr.New(apperr.ConnectionNotFound, "No such connection.")
	id, err := uuid.Parse(connectionID)
	if err != nil {
		return notFound
	}
	// Before the deletion: a process that is stopping could not revoke any more.
	if !c.lasting.enter() {
		return apperr.New(apperr.ServerUnavailable, "The server is stopping.")
	}
	providerID, stored, err := c.store.DeleteConnection(ctx, userID, id)
	if err != nil {
		c.lasting.leave()
		if errors.Is(err, ErrNotFound) {
			return notFound
		}
		return err
	}
	end := c.revoking.begin(access{userID, providerID})
	c.lasting.run(ctx, "revocation", func(ctx context.Context) error {
		defer end()
		c.revoke(ctx, userID, providerID, stored)
		return nil
	})
	return nil
}

// access is what a user gave the product at one provider.
type access struct {
	userID     uuid.UUID
	providerID string
}

// revocations are those that this process has not ended. A provider may withdraw
// everything that the user granted when it is given one token, as Google does: a
// revocation that arrives after a new authorization would end that one too. Another
// process does not know of them.
type revocations struct {
	mu sync.Mutex
	// ended has a channel for the last one of each access, closed at its end.
	ended map[access]chan struct{}
}

// begin notes a revocation, until the returned function is called.
func (r *revocations) begin(of access) (end func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ended := make(chan struct{})
	if r.ended == nil {
		r.ended = map[access]chan struct{}{}
	}
	r.ended[of] = ended
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.ended[of] == ended {
			delete(r.ended, of)
		}
		close(ended)
	}
}

// wait returns once the revocation of this access has ended, or after limit.
func (r *revocations) wait(ctx context.Context, of access, limit time.Duration) {
	r.mu.Lock()
	ended := r.ended[of]
	r.mu.Unlock()
	if ended == nil {
		return
	}
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-ended:
	case <-timer.C:
	case <-ctx.Done():
	}
}

// revoke only logs a failure, by its kind: its text may quote a token.
func (c *Connections) revoke(ctx context.Context, userID uuid.UUID, providerID string, stored Stored) {
	log := c.logger.With(slog.String("provider", providerID), slog.String("user_id", userID.String()))
	p := c.providers[providerID]
	if p.revoke == nil {
		log.InfoContext(ctx, "connection deleted, the provider has no revocation")
		return
	}
	given, err := c.openAll(stored)
	if err != nil {
		log.ErrorContext(ctx, "the tokens of a deleted connection cannot be read: they are not revoked", slog.Any("error", err))
		return
	}
	given.Client, given.ClientID, given.ClientSecret = c.client, p.config.ClientID, p.config.ClientSecret
	ctx, cancel := context.WithTimeout(ctx, c.settings.RevokeTimeout)
	defer cancel()
	if err := p.revoke(ctx, given); err != nil {
		log.WarnContext(ctx, "connection deleted, but its revocation failed", describe(err))
		return
	}
	log.InfoContext(ctx, "connection deleted and revoked")
}

// openAll reads everything that the database held of a connection.
func (c *Connections) openAll(stored Stored) (catalog.Revocation, error) {
	var given catalog.Revocation
	for _, sealed := range []struct {
		value, aad []byte
		into       *string
	}{
		{stored.Tokens.Access, aad.AccessToken(stored.ConnectionID), &given.AccessToken},
		{stored.Tokens.Refresh, aad.RefreshToken(stored.ConnectionID), &given.RefreshToken},
		{stored.Tokens.Secret, aad.Secret(stored.ConnectionID), &given.Secret},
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
	return given, nil
}
