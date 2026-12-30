package app

import (
	"context"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// StatusMissing is the answer of Check for a provider that the user has not
// connected. The database never holds it.
const StatusMissing Status = "missing"

// maxChecks bounds the providers of one Check.
const maxChecks = 100

// Check returns whether userID can use each provider, in the order asked. One
// that takes no account is always connected.
func (c *Connections) Check(ctx context.Context, userID uuid.UUID, providerIDs []string) ([]Status, error) {
	if len(providerIDs) > maxChecks {
		return nil, apperr.New(apperr.RequestInvalid, "At most 100 providers are checked at once.")
	}
	var withAccount []string
	for _, id := range providerIDs {
		if _, ok := c.providers[id]; ok {
			withAccount = append(withAccount, id)
		}
	}
	var stored map[string]Status
	if len(withAccount) > 0 {
		var err error
		if stored, err = c.store.Statuses(ctx, userID, withAccount); err != nil {
			return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The connections cannot be read.")
		}
	}
	statuses := make([]Status, len(providerIDs))
	for i, id := range providerIDs {
		status, found := stored[id]
		switch _, takesAccount := c.providers[id]; {
		case !takesAccount:
			status = StatusConnected
		case !found:
			status = StatusMissing
		}
		statuses[i] = status
	}
	return statuses, nil
}
