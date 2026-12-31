package app_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // RFC 6238, what authenticator applications compute
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/authkit/storage/postgres"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// totpCode is what an authenticator application shows at a given time (RFC 6238).
func totpCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha1.New, key)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(at.Unix()/30))) //nolint:gosec // the clock is after 1970
	sum := mac.Sum(nil)
	value := binary.BigEndian.Uint32(sum[sum[len(sum)-1]&0xf:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000)
}

// queued counts the event jobs. It fails with err.
type queued struct {
	n   int
	err error
}

func (q *queued) EnqueueTx(context.Context, pgx.Tx, uuid.UUID) error {
	q.n++
	return q.err
}

func (f *fixture) kinds(t *testing.T) []string {
	t.Helper()
	rows, err := f.pool.Query(t.Context(), "SELECT kind FROM outbox_events ORDER BY occurred_at")
	if err != nil {
		t.Fatal(err)
	}
	kinds, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return kinds
}

func TestTheSecondFactorIsEnabledAndDisabled(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	jobs := &queued{}
	accounts := f.on(f.store.WithOutbox(postgres.NewOutbox(jobs)))
	f.confirmed(t)
	token := f.login(t).Token

	_, err := accounts.ConfirmTOTPEnrolment(ctx, token, "000000")
	wantCode(t, err, apperr.AuthEnrolmentNotStarted)
	wantCode(t, accounts.DisableTOTP(ctx, token), apperr.AuthFactorNotEnabled)
	_, err = accounts.RegenerateRecoveryCodes(ctx, token)
	wantCode(t, err, apperr.AuthFactorNotEnabled)

	enrolment, err := accounts.StartTOTPEnrolment(ctx, token)
	if err != nil || !strings.HasPrefix(enrolment.URI, "otpauth://totp/AREA:") || enrolment.Secret == "" {
		t.Fatalf("StartTOTPEnrolment() = %v", err)
	}
	var sealed []byte
	if err := f.pool.QueryRow(ctx, "SELECT secret_sealed FROM totp_credentials").Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(enrolment.Secret)
	if err != nil || bytes.Contains(sealed, key) || bytes.Contains(sealed, []byte(enrolment.Secret)) {
		t.Fatalf("the database holds the secret in clear (%v)", err)
	}

	wrong := totpCode(t, enrolment.Secret, f.clock.Now().Add(time.Hour))
	_, err = accounts.ConfirmTOTPEnrolment(ctx, token, wrong)
	wantCode(t, err, apperr.AuthInvalidSecondStep)
	factors, err := accounts.Factors(ctx, token)
	if err != nil || factors.TOTP.Enabled || factors.RecoveryCodes != 0 {
		t.Fatalf("after a wrong code: %+v, %v", factors, err)
	}

	// Not even the right code enables TOTP once the sign-in is no longer recent.
	f.clock.Advance(reauthWindow)
	_, err = accounts.ConfirmTOTPEnrolment(ctx, token, totpCode(t, enrolment.Secret, f.clock.Now()))
	wantCode(t, err, apperr.AuthReauthenticationRequired)
	if _, err := accounts.Reauthenticate(ctx, token, password); err != nil {
		t.Fatal(err)
	}

	codes, err := accounts.ConfirmTOTPEnrolment(ctx, token, totpCode(t, enrolment.Secret, f.clock.Now()))
	if err != nil || len(codes) != 10 {
		t.Fatalf("ConfirmTOTPEnrolment() = %d codes, %v", len(codes), err)
	}
	factors, err = accounts.Factors(ctx, token)
	if err != nil || !factors.TOTP.Enabled || !factors.TOTP.Since.Equal(f.clock.Now()) || factors.RecoveryCodes != 10 {
		t.Fatalf("Factors() = %+v, %v", factors, err)
	}
	_, err = accounts.ConfirmTOTPEnrolment(ctx, token, totpCode(t, enrolment.Secret, f.clock.Now()))
	wantCode(t, err, apperr.AuthFactorAlreadyEnabled)
	_, err = accounts.StartTOTPEnrolment(ctx, token)
	wantCode(t, err, apperr.AuthFactorAlreadyEnabled)

	// The sign-in is no longer recent: the sensitive operations are refused and change nothing.
	f.clock.Advance(reauthWindow)
	_, err = accounts.StartTOTPEnrolment(ctx, token)
	wantCode(t, err, apperr.AuthReauthenticationRequired)
	_, err = accounts.RegenerateRecoveryCodes(ctx, token)
	wantCode(t, err, apperr.AuthReauthenticationRequired)
	wantCode(t, accounts.DisableTOTP(ctx, token), apperr.AuthReauthenticationRequired)
	if _, err := accounts.Reauthenticate(ctx, token, password); err != nil {
		t.Fatal(err)
	}

	again, err := accounts.RegenerateRecoveryCodes(ctx, token)
	if err != nil || len(again) != 10 || slices.Contains(codes, again[0]) || f.count(t, "recovery_codes") != 10 {
		t.Fatalf("RegenerateRecoveryCodes() = %d codes, %v", len(again), err)
	}

	// A change whose event cannot be queued is not made.
	jobs.err = errors.New("queue is down")
	if err := accounts.DisableTOTP(ctx, token); err == nil {
		t.Fatal("disabled without its event")
	}
	if f.count(t, "totp_credentials") != 1 || f.count(t, "recovery_codes") != 10 {
		t.Fatal("the failed change was kept")
	}
	jobs.err = nil
	if err := accounts.DisableTOTP(ctx, token); err != nil {
		t.Fatal(err)
	}
	if f.count(t, "totp_credentials") != 0 || f.count(t, "recovery_codes") != 0 {
		t.Fatal("something is left of the second factor")
	}
	if got := f.kinds(t); !slices.Equal(got, []string{"factor_enabled", "factor_disabled"}) {
		t.Fatalf("events = %v", got)
	}
	logs := f.logs.String()
	if !strings.Contains(logs, "totp.enabled") || !strings.Contains(logs, "totp.disabled") {
		t.Fatalf("logs = %s", logs)
	}
	for _, secret := range append([]string{enrolment.Secret}, codes...) {
		if strings.Contains(logs, secret) {
			t.Fatal("a secret is in the logs")
		}
	}
}

func TestAStaffMemberKeepsTheirSecondFactor(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	secret, _ := f.enrolled(t)
	// Written directly: a first role given by the store removes the factors.
	if _, err := f.pool.Exec(ctx, "INSERT INTO staff_roles (user_id, role, granted_at) SELECT id, 'support', now() FROM users"); err != nil {
		t.Fatal(err)
	}
	session, err := f.pass(f.challenge(t), "totp", totpCode(t, secret, f.clock.Now()))
	if err != nil {
		t.Fatal(err)
	}
	wantCode(t, f.accounts.DisableTOTP(ctx, session.Token), apperr.AuthFactorRequired)
}

func TestTheSecondFactorNeedsASession(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	_, err := f.accounts.Factors(ctx, "unknown")
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.StartTOTPEnrolment(ctx, "unknown")
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.ConfirmTOTPEnrolment(ctx, "unknown", "000000")
	wantCode(t, err, apperr.AuthUnauthenticated)
	wantCode(t, f.accounts.DisableTOTP(ctx, "unknown"), apperr.AuthUnauthenticated)
	_, err = f.accounts.RegenerateRecoveryCodes(ctx, "unknown")
	wantCode(t, err, apperr.AuthUnauthenticated)
}
