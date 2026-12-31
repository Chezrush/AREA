package grpcapi_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var aPasskey = passkey.Passkey{ID: uuid.MustParse("0198c0de-0000-7000-8000-000000000001"), Name: "Laptop", CreatedAt: enabledSince, Synced: true}

func (a *accounts) BeginPasskeyRegistration(_ context.Context, token string) (passkey.Ceremony, error) {
	a.given = []string{token}
	return passkey.Ceremony{Options: []byte(`{}`), ExpiresAt: enabledSince}, a.err
}

func (a *accounts) RegisterPasskey(_ context.Context, token, name string, response []byte) (passkey.Registered, error) {
	a.given = []string{token, name, string(response)}
	return passkey.Registered{Passkey: aPasskey, RecoveryCodes: []string{"one"}}, a.err
}

func (a *accounts) RenamePasskey(_ context.Context, token string, id uuid.UUID, name string) error {
	a.given = []string{token, id.String(), name}
	return a.err
}

func (a *accounts) DeletePasskey(_ context.Context, token string, id uuid.UUID) error {
	a.given = []string{token, id.String()}
	return a.err
}

func (a *accounts) BeginPasskeySecondStep(_ context.Context, challenge string) (passkey.Ceremony, error) {
	a.given = []string{challenge}
	return passkey.Ceremony{Options: []byte(`{}`), ExpiresAt: enabledSince}, a.err
}

func (a *accounts) BeginPasskeyReauthentication(_ context.Context, token string) (passkey.Ceremony, error) {
	a.given = []string{token}
	return passkey.Ceremony{Options: []byte(`{}`), ExpiresAt: enabledSince}, a.err
}

func (a *accounts) ReauthenticateWithPasskey(_ context.Context, token string, assertion []byte) (time.Time, error) {
	a.given = []string{token, string(assertion)}
	return enabledSince, a.err
}

func TestThePasskeyAssertionsAreCarriedToTheirUseCases(t *testing.T) {
	ctx := t.Context()
	fake := &accounts{}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	step, err := server.BeginPasskeySecondStep(ctx, &identityv1.BeginPasskeySecondStepRequest{Challenge: "c"})
	if err != nil || string(step.GetOptionsJson()) != "{}" || !slices.Equal(fake.given, []string{"c"}) {
		t.Fatalf("BeginPasskeySecondStep() = %v, %v", step, err)
	}
	again, err := server.BeginPasskeyReauthentication(ctx, &identityv1.BeginPasskeyReauthenticationRequest{SessionToken: "s"})
	if err != nil || string(again.GetOptionsJson()) != "{}" || !slices.Equal(fake.given, []string{"s"}) {
		t.Fatalf("BeginPasskeyReauthentication() = %v, %v", again, err)
	}
	_, err = server.CompleteSecondStep(ctx, &identityv1.CompleteSecondStepRequest{Challenge: "c", Method: "passkey", PasskeyAssertionJson: []byte("a")})
	if err != nil || !slices.Equal(fake.given, []string{"c", "passkey", "a"}) {
		t.Fatalf("CompleteSecondStep(): %v, given %v", err, fake.given)
	}
	proof := &identityv1.ReauthenticateRequest{SessionToken: "s", Proof: &identityv1.ReauthenticateRequest_PasskeyAssertionJson{PasskeyAssertionJson: []byte("a")}}
	res, err := server.Reauthenticate(ctx, proof)
	if err != nil || !res.GetReauthenticatedUntil().AsTime().Equal(enabledSince) || !slices.Equal(fake.given, []string{"s", "a"}) {
		t.Fatalf("Reauthenticate() = %v, %v", res, err)
	}

	fake.err = apperr.New(apperr.AuthChallengeExpired, "over")
	if _, err := server.BeginPasskeySecondStep(ctx, &identityv1.BeginPasskeySecondStepRequest{}); apperr.From(err).Code != apperr.AuthChallengeExpired {
		t.Fatalf("BeginPasskeySecondStep() = %v", err)
	}
	fake.err = apperr.New(apperr.AuthFactorNotEnabled, "none")
	if _, err := server.BeginPasskeyReauthentication(ctx, &identityv1.BeginPasskeyReauthenticationRequest{}); apperr.From(err).Code != apperr.AuthFactorNotEnabled {
		t.Fatalf("BeginPasskeyReauthentication() = %v", err)
	}
}

func TestThePasskeyCallsMapTheirValuesAndRefusals(t *testing.T) {
	ctx := t.Context()
	fake := &accounts{}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))
	id := aPasskey.ID.String()

	begun, err := server.BeginPasskeyRegistration(ctx, &identityv1.BeginPasskeyRegistrationRequest{SessionToken: "s"})
	if err != nil || string(begun.GetOptionsJson()) != "{}" || !begun.GetExpiresAt().AsTime().Equal(enabledSince) {
		t.Fatalf("BeginPasskeyRegistration() = %v, %v", begun, err)
	}
	registered, err := server.RegisterPasskey(ctx, &identityv1.RegisterPasskeyRequest{SessionToken: "s", Name: "Laptop", CredentialJson: []byte("{}")})
	stored := registered.GetPasskey()
	if err != nil || stored.GetId() != id || !stored.GetSynced() || stored.GetLastUsedAt() != nil ||
		!slices.Equal(registered.GetRecoveryCodes(), []string{"one"}) || !slices.Equal(fake.given, []string{"s", "Laptop", "{}"}) {
		t.Fatalf("RegisterPasskey() = %v, %v", registered, err)
	}
	_, err = server.RenamePasskey(ctx, &identityv1.RenamePasskeyRequest{SessionToken: "s", PasskeyId: id, Name: "Desk"})
	if err != nil || !slices.Equal(fake.given, []string{"s", id, "Desk"}) {
		t.Fatalf("RenamePasskey(): %v, given %v", err, fake.given)
	}
	if _, err := server.DeletePasskey(ctx, &identityv1.DeletePasskeyRequest{SessionToken: "s", PasskeyId: id}); err != nil {
		t.Fatal(err)
	}
	_, err = server.DeletePasskey(ctx, &identityv1.DeletePasskeyRequest{SessionToken: "s", PasskeyId: "nope"})
	if status.Code(err) != codes.NotFound || apperr.From(err).Code != apperr.AuthPasskeyNotFound {
		t.Fatalf("an unreadable id: %v", err)
	}

	fake.err = apperr.New(apperr.AuthPasskeyRejected, "refused")
	for name, call := range map[string]func() error{
		"begin": func() error {
			_, err := server.BeginPasskeyRegistration(ctx, &identityv1.BeginPasskeyRegistrationRequest{})
			return err
		},
		"register": func() error {
			_, err := server.RegisterPasskey(ctx, &identityv1.RegisterPasskeyRequest{})
			return err
		},
		"rename": func() error {
			_, err := server.RenamePasskey(ctx, &identityv1.RenamePasskeyRequest{PasskeyId: id})
			return err
		},
		"delete": func() error {
			_, err := server.DeletePasskey(ctx, &identityv1.DeletePasskeyRequest{PasskeyId: id})
			return err
		},
	} {
		if err := call(); apperr.From(err).Code != apperr.AuthPasskeyRejected {
			t.Errorf("%s: %v", name, err)
		}
	}
}
