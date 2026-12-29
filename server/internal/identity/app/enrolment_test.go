package app_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

func (m *mailer) SendEnrolmentCode(_ context.Context, to, locale, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, sent{to, locale, code})
	return nil
}

func (f *fixture) grant(t *testing.T, user app.User) {
	t.Helper()
	if _, err := f.store.GrantRole(context.Background(), storage.StaffRole{UserID: user.ID, Role: principal.Support, GrantedAt: f.clock.Now()}); err != nil {
		t.Fatal(err)
	}
}

// enrollStaff signs in a member of the staff for the first time and returns the session, the
// secret and the recovery codes.
func (f *fixture) enrollStaff(t *testing.T) (session app.Session, secret string, codes []string) {
	t.Helper()
	ctx := context.Background()
	f.clock.Advance(time.Minute) // a new code can be sent
	first := f.login(t)
	if first.Token != "" || first.SecondStep == nil || !first.EnrolmentRequired || len(first.SecondStep.Methods) != 0 {
		t.Fatalf("login = %+v", first)
	}
	enrolment, err := f.accounts.StartStaffEnrolment(ctx, first.SecondStep.Token, f.mailer.sent[len(f.mailer.sent)-1].token)
	if err != nil {
		t.Fatal(err)
	}
	session, codes, err = f.accounts.ConfirmStaffEnrolment(ctx, first.SecondStep.Token, totpCode(t, enrolment.Secret, f.clock.Now()))
	if err != nil {
		t.Fatal(err)
	}
	return session, enrolment.Secret, codes
}

func TestAStaffMemberEnrollsAtTheFirstSignIn(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.register(t, request())
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, password); err != nil {
		t.Fatal(err)
	}
	f.grant(t, user)

	first := f.login(t)
	mail := f.mailer.sent[len(f.mailer.sent)-1]
	if mail.to != email || mail.locale != "fr" || f.count(t, "sessions") != 0 || f.count(t, "totp_credentials") != 0 {
		t.Fatalf("mail to %s in %s, %d sessions", mail.to, mail.locale, f.count(t, "sessions"))
	}
	// The password alone registers no phone, and its challenge passes no second step.
	_, err := f.accounts.StartTOTPEnrolment(ctx, first.SecondStep.Token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.pass(first.SecondStep.Token, "totp", "000000")
	wantCode(t, err, apperr.AuthChallengeExpired)
	_, _, err = f.accounts.ConfirmStaffEnrolment(ctx, first.SecondStep.Token, "000000")
	wantCode(t, err, apperr.AuthEnrolmentNotStarted)
	_, err = f.accounts.StartStaffEnrolment(ctx, first.SecondStep.Token, "")
	wantFields(t, err, "/code validation.required")
	_, _, err = f.accounts.ConfirmStaffEnrolment(ctx, first.SecondStep.Token, "")
	wantFields(t, err, "/code validation.required")
	if f.count(t, "totp_credentials") != 0 {
		t.Fatal("a secret exists before the e-mail code")
	}

	session, secret, codes := f.enrollStaff(t)
	if session.Level != 2 || len(codes) != 10 {
		t.Fatalf("level %d, %d codes", session.Level, len(codes))
	}
	if valid, err := f.accounts.ValidateSession(ctx, session.Token); err != nil || valid.Level != 2 {
		t.Fatalf("ValidateSession() = %v", err)
	}
	for _, hidden := range []string{secret, codes[0], f.mailer.sent[len(f.mailer.sent)-1].token, session.Token} {
		if strings.Contains(f.logs.String(), hidden) {
			t.Fatal("a secret is in the logs")
		}
	}
}

// A role given to a signed-in account ends its sessions, and the TOTP signs in without the
// passkey.
func TestAStaffMemberWithoutTOTPHasNoSession(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.confirmed(t)
	token := f.login(t).Token
	f.grant(t, user)
	_, err := f.accounts.ValidateSession(ctx, token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.StartTOTPEnrolment(ctx, token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	defer func() {
		_, err := f.accounts.ValidateSession(ctx, token)
		wantCode(t, err, apperr.AuthUnauthenticated)
	}()

	session, secret, _ := f.enrollStaff(t)
	// A passkey added afterwards is not needed.
	passkey := storage.Passkey{
		ID: user.ID, UserID: user.ID, RPID: "localhost", CredentialID: []byte("credential"),
		PublicKey: []byte("key"), Transports: []string{}, Name: "key", CreatedAt: f.clock.Now(),
	}
	if _, err := f.store.CreatePasskey(ctx, passkey, nil); err != nil {
		t.Fatal(err)
	}
	// Without the passkey at hand, the TOTP signs in.
	f.clock.Advance(time.Minute)
	if _, err := f.pass(f.challenge(t), "totp", totpCode(t, secret, f.clock.Now())); err != nil || session.Token == "" {
		t.Fatal(err)
	}
}

// A recovery code of the staff reopens the enrollment: the former sessions end and the password
// alone gives none.
func TestAReopenedEnrollmentGoesThroughTheEmailCodeAgain(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.confirmed(t)
	f.grant(t, user)
	session, _, codes := f.enrollStaff(t)

	envelope, err := crypto.NewEnvelope(bytes.Repeat([]byte{1}, crypto.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := totp.New(f.store, envelope, app.Secrets{}, f.clock, "AREA", slog.New(slog.DiscardHandler))
	if _, err := authenticator.Reopen(ctx, user.ID, email, codes[0]); err != nil {
		t.Fatal(err)
	}
	_, err = f.accounts.ValidateSession(ctx, session.Token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	f.clock.Advance(time.Minute)
	if again, _, _ := f.enrollStaff(t); again.Level != 2 {
		t.Fatalf("level %d", again.Level)
	}
	_, err = f.accounts.ValidateSession(ctx, session.Token)
	wantCode(t, err, apperr.AuthUnauthenticated)
}

func TestTheRefusalsOfAStaffLoginKeepTheirCode(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.grant(t, f.confirmed(t))

	f.mailer.err = errors.New("mail: connect: refused")
	_, err := f.accounts.Login(ctx, email, password, false)
	wantCode(t, err, apperr.ServerUnavailable)
	f.mailer.err = nil

	f.clock.Advance(time.Minute)
	challenge := f.login(t).SecondStep.Token
	wrong := "000000"
	if f.mailer.sent[len(f.mailer.sent)-1].token == wrong {
		wrong = "000001"
	}
	_, err = f.accounts.StartStaffEnrolment(ctx, challenge, wrong)
	wantCode(t, err, apperr.AuthInvalidSecondStep)
	for range 4 {
		_, err = f.accounts.StartStaffEnrolment(ctx, challenge, wrong)
		wantCode(t, err, apperr.AuthInvalidSecondStep)
	}
	f.clock.Advance(time.Minute)
	_, err = f.accounts.Login(ctx, email, password, false)
	wantCode(t, err, apperr.AuthRateLimited)
	if refused, ok := errors.AsType[*apperr.Error](err); !ok || refused.RetryAfter != 8*time.Minute {
		t.Fatalf("Retry-After of %v", err)
	}
}

func TestABackOfficeSignInIsOnlyForTheStaff(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.register(t, request())
	refused := func(secret string) {
		t.Helper()
		session, err := f.accounts.Login(ctx, email, secret, true)
		wantCode(t, err, apperr.AuthInvalidCredentials)
		if session.Token != "" || session.SecondStep != nil {
			t.Fatal("a refused sign-in opened something")
		}
	}

	refused(password) // unconfirmed
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, password); err != nil {
		t.Fatal(err)
	}
	refused(password)
	refused("wrong password!")
	// A user of the product with a second factor gets no challenge either.
	token := f.login(t).Token
	enrolment, err := f.accounts.StartTOTPEnrolment(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.accounts.ConfirmTOTPEnrolment(ctx, token, totpCode(t, enrolment.Secret, f.clock.Now())); err != nil {
		t.Fatal(err)
	}
	refused(password)
	if f.count(t, "sessions") != 1 || f.count(t, "login_challenges") != 0 || f.count(t, "enrolment_challenges") != 0 {
		t.Fatal("a refused sign-in left something")
	}

	// The first sign-in of a staff member, then the next one.
	f.grant(t, user)
	f.clock.Advance(time.Minute)
	first, err := f.accounts.Login(ctx, email, password, true)
	if err != nil || !first.EnrolmentRequired || first.Token != "" {
		t.Fatalf("Login() = %v", err)
	}
	started, err := f.accounts.StartStaffEnrolment(ctx, first.SecondStep.Token, f.mailer.sent[len(f.mailer.sent)-1].token)
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := f.accounts.ConfirmStaffEnrolment(ctx, first.SecondStep.Token, totpCode(t, started.Secret, f.clock.Now()))
	if err != nil || !session.BackOffice {
		t.Fatalf("ConfirmStaffEnrolment() = %v, %v", session.BackOffice, err)
	}

	f.clock.Advance(time.Minute)
	next, err := f.accounts.Login(ctx, email, password, true)
	if err != nil || next.Token != "" || next.SecondStep == nil {
		t.Fatalf("Login() = %v", err)
	}
	session, err = f.pass(next.SecondStep.Token, "totp", totpCode(t, started.Secret, f.clock.Now()))
	if err != nil || !session.BackOffice {
		t.Fatalf("CompleteSecondStep() = %v, %v", session.BackOffice, err)
	}
	valid, err := f.accounts.ValidateSession(ctx, session.Token)
	if err != nil || !valid.BackOffice || valid.Level != 2 || !slices.Equal(valid.Roles, []principal.Role{principal.Support}) {
		t.Fatalf("ValidateSession() = %+v, %v", valid, err)
	}
}
