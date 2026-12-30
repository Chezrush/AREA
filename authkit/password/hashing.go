package password

import (
	"context"
	"fmt"
)

// hashSlot waits for one of the hashing slots and returns what frees it.
func (a *Accounts) hashSlot(ctx context.Context) (release func(), err error) {
	select {
	case a.hashing <- struct{}{}:
		return func() { <-a.hashing }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %w", ErrBusy, ctx.Err())
	}
}

func (a *Accounts) hashPassword(ctx context.Context, password string) (string, error) {
	release, err := a.hashSlot(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return a.hasher.HashPassword(password), nil
}

func (a *Accounts) verifyPassword(ctx context.Context, password, hash string) (bool, error) {
	release, err := a.hashSlot(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	return a.hasher.VerifyPassword(password, hash)
}
