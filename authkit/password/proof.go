package password

import (
	"context"

	"github.com/Chezrush/AREA/authkit/storage"
)

// Proof is a password given again by the user of a session (session.Proof).
type Proof struct {
	accounts *Accounts
	password string
}

// Proof returns the proof that password makes.
func (a *Accounts) Proof(password string) Proof { return Proof{accounts: a, password: password} }

// Verify returns ErrWrongCredentials when this is not the password of user, and
// a ValidationError when no account could have it.
func (p Proof) Verify(ctx context.Context, user storage.User) error {
	if invalid := checkPassword(p.password); len(invalid) > 0 {
		return invalid
	}
	account, err := p.accounts.store.Account(ctx, user.Email)
	if notFound(err) {
		return ErrWrongCredentials
	}
	if err != nil {
		return err
	}
	right, err := p.accounts.verifyPassword(ctx, p.password, account.PasswordHash)
	if err != nil {
		return err
	}
	if !right || account.ID != user.ID {
		return ErrWrongCredentials
	}
	return nil
}
