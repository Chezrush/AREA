package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage/postgres"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestAPasskeyIsRegisteredListedRenamedAndRemoved(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	jobs := &queued{}
	accounts := f.on(f.store.WithOutbox(postgres.NewOutbox(jobs)))
	f.confirmed(t)
	token := f.login(t).Token

	ceremony, err := accounts.BeginPasskeyRegistration(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	registered, err := accounts.RegisterPasskey(ctx, token, " Key ", registrationAnswer(t, ceremony.Options, origin, []byte("credential-1")))
	if err != nil || registered.Passkey.Name != "Key" || len(registered.RecoveryCodes) != 10 {
		t.Fatalf("RegisterPasskey() = %+v, %v", registered.Passkey, err)
	}
	id := registered.Passkey.ID

	wantCode(t, accounts.RenamePasskey(ctx, token, uuid.NewV7(), "Other"), apperr.AuthPasskeyNotFound)
	wantFields(t, accounts.RenamePasskey(ctx, token, id, "a\nb"), "/name validation.invalid")
	if err := accounts.RenamePasskey(ctx, token, id, "Laptop"); err != nil {
		t.Fatal(err)
	}
	factors, err := accounts.Factors(ctx, token)
	if err != nil || len(factors.Passkeys) != 1 || factors.Passkeys[0].Name != "Laptop" || factors.RecoveryCodes != 10 {
		t.Fatalf("Factors() = %+v, %v", factors, err)
	}

	// The same credential cannot be registered twice.
	ceremony, err = accounts.BeginPasskeyRegistration(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	_, err = accounts.RegisterPasskey(ctx, token, "Again", registrationAnswer(t, ceremony.Options, origin, []byte("credential-1")))
	wantCode(t, err, apperr.AuthPasskeyAlreadyRegistered)

	// Without a recent proof of identity, nothing is added or removed; a name still changes.
	f.clock.Advance(reauthWindow)
	_, err = accounts.BeginPasskeyRegistration(ctx, token)
	wantCode(t, err, apperr.AuthReauthenticationRequired)
	_, err = accounts.RegisterPasskey(ctx, token, "Late", []byte(`{}`))
	wantCode(t, err, apperr.AuthReauthenticationRequired)
	wantCode(t, accounts.DeletePasskey(ctx, token, id), apperr.AuthReauthenticationRequired)
	if err := accounts.RenamePasskey(ctx, token, id, "Desk"); err != nil {
		t.Fatal(err)
	}
	if got := f.count(t, "webauthn_credentials"); got != 1 {
		t.Fatalf("%d passkeys", got)
	}

	if _, err := accounts.Reauthenticate(ctx, token, password); err != nil {
		t.Fatal(err)
	}
	if err := accounts.DeletePasskey(ctx, token, id); err != nil {
		t.Fatal(err)
	}
	wantCode(t, accounts.DeletePasskey(ctx, token, id), apperr.AuthPasskeyNotFound)
	factors, err = accounts.Factors(ctx, token)
	if err != nil || len(factors.Passkeys) != 0 || factors.RecoveryCodes != 0 {
		t.Fatalf("Factors() after removal = %+v, %v", factors, err)
	}
	if got := f.kinds(t); !slices.Equal(got, []string{"passkey_added", "passkey_removed"}) || jobs.n != 2 {
		t.Fatalf("events %v, %d jobs", got, jobs.n)
	}
}

func TestAWrongOrLatePasskeyAnswerIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	token := f.login(t).Token
	begin := func() []byte {
		t.Helper()
		ceremony, err := f.accounts.BeginPasskeyRegistration(ctx, token)
		if err != nil {
			t.Fatal(err)
		}
		return ceremony.Options
	}
	register := func(answer []byte) error {
		t.Helper()
		_, err := f.accounts.RegisterPasskey(ctx, token, "Key", answer)
		return err
	}

	options := begin()
	wantCode(t, register(registrationAnswer(t, options, "https://evil.example", []byte("c"))), apperr.AuthPasskeyRejected)
	// The refused answer used the ceremony up.
	wantCode(t, register(registrationAnswer(t, options, origin, []byte("c"))), apperr.AuthEnrolmentNotStarted)

	options = begin()
	f.clock.Advance(5 * time.Minute)
	wantCode(t, register(registrationAnswer(t, options, origin, []byte("c"))), apperr.AuthEnrolmentNotStarted)

	if got := f.count(t, "webauthn_credentials"); got != 0 {
		t.Fatalf("%d passkeys", got)
	}
}

// The event is written with the passkey: when it cannot be, neither is.
func TestAPasskeyIsNotStoredWithoutItsEvent(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	accounts := f.on(f.store.WithOutbox(postgres.NewOutbox(&queued{err: errors.New("queue down")})))
	f.confirmed(t)
	token := f.login(t).Token
	ceremony, err := accounts.BeginPasskeyRegistration(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := accounts.RegisterPasskey(ctx, token, "Key", registrationAnswer(t, ceremony.Options, origin, []byte("c"))); err == nil {
		t.Fatal("registered")
	}
	if passkeys, codes := f.count(t, "webauthn_credentials"), f.count(t, "recovery_codes"); passkeys != 0 || codes != 0 {
		t.Fatalf("%d passkeys and %d codes left", passkeys, codes)
	}
}
