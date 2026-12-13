package app

import (
	"context"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// The page sizes of the API contract.
const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// List returns one page of the connections of userID, oldest first, and the
// cursor of the next page, empty on the last one. A limit of 0 is the default.
func (c *Connections) List(ctx context.Context, userID uuid.UUID, limit int, cursor string) ([]Connection, string, error) {
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 1 || limit > maxPageSize {
		return nil, "", apperr.New(apperr.RequestInvalid, "The limit is between 1 and 100.")
	}
	var after uuid.UUID
	if cursor != "" {
		var err error
		if after, err = uuid.Parse(cursor); err != nil {
			return nil, "", apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
	}
	// One more than asked tells whether another page follows.
	connections, err := c.store.Connections(ctx, userID, after, limit+1)
	if err != nil {
		return nil, "", err
	}
	if len(connections) <= limit {
		return connections, "", nil
	}
	return connections[:limit], connections[limit-1].ID.String(), nil
}
