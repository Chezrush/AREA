package password

import (
	"context"
	"errors"
	"testing"

	"github.com/Chezrush/AREA/authkit/storage"
)

// With every slot taken, a request waits, then gives up instead of hashing.
func TestHashingIsBounded(t *testing.T) {
	accounts := New(nil, fakeSecrets{}, nil, nil, Settings{HashConcurrency: 1}, nil)
	release, err := accounts.hashSlot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = accounts.hashPassword(ctx, "correct horse battery")
	if !errors.Is(err, ErrBusy) || !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want ErrBusy", err)
	}
	release()
	if _, err := accounts.hashPassword(context.Background(), "correct horse battery"); err != nil {
		t.Fatalf("after the release: %v", err)
	}
}

type fakeSecrets struct{}

func (fakeSecrets) HashPassword(string) string                  { return "hash" }
func (fakeSecrets) VerifyPassword(string, string) (bool, error) { return false, nil }
func (fakeSecrets) NewToken() string                            { return "token" }
func (fakeSecrets) HashToken(string) []byte                     { return nil }

type noAccount struct{ Store }

func (noAccount) Account(context.Context, string) (storage.Account, error) {
	return storage.Account{}, storage.ErrNotFound
}

// An unknown email is refused only after a password verification, so that the
// time of a login does not tell which addresses have an account.
func TestAnUnknownEmailCostsAVerification(t *testing.T) {
	accounts := New(noAccount{}, fakeSecrets{}, nil, nil, Settings{HashConcurrency: 1}, nil)
	release, err := accounts.hashSlot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = accounts.Authenticate(ctx, "nobody@example.org", "correct horse battery")
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("err = %v, want ErrBusy: no verification was waited for", err)
	}
}
