package session

import (
	"context"

	"github.com/Chezrush/AREA/authkit/storage"
)

// In returns the use cases with their new sessions stored through creator, to open one in the
// transaction of another change. Everything else goes to the store as before.
func (s *Sessions) In(creator storage.SessionCreator) *Sessions {
	bound := *s
	bound.store = createThrough{Sessions: s.store, creator: creator}
	return &bound
}

type createThrough struct {
	storage.Sessions
	creator storage.SessionCreator
}

func (c createThrough) CreateSession(ctx context.Context, session storage.NewSession) error {
	return c.creator.CreateSession(ctx, session)
}
