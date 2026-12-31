package password_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"uuid"

	"github.com/Chezrush/AREA/authkit/password"
	"github.com/Chezrush/AREA/authkit/storage"
)

const newSecret = "a new passphrase of mine"

// confirmed registers and confirms an account.
func (f *fixture) confirmed(t *testing.T, address string) storage.User {
	t.Helper()
	ctx := context.Background()
	user, err := f.accounts.Register(ctx, password.Registration{Email: address, Password: secret})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	token := f.mailer.sent[len(f.mailer.sent)-1].token
	if err := f.accounts.ConfirmEmail(ctx, token, secret); err != nil {
		t.Fatalf("ConfirmEmail: %v", err)
	}
	return user
}

// request asks for a reset link and waits for what follows.
func (f *fixture) request(t *testing.T, address string) {
	t.Helper()
	if err := f.accounts.RequestPasswordReset(context.Background(), address, "fr"); err != nil {
		t.Fatalf("RequestPasswordReset: %v", err)
	}
	f.accounts.Wait()
}

func (f *fixture) resetToken(t *testing.T, address string) string {
	t.Helper()
	before := len(f.mailer.resets)
	f.request(t, address)
	if len(f.mailer.resets) != before+1 {
		t.Fatalf("got %d reset emails, want %d", len(f.mailer.resets), before+1)
	}
	return f.mailer.resets[before].token
}

func (f *fixture) countRows(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func (f *fixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), query, args...); err != nil {
		t.Fatalf("exec: %v", err)
	}
}

func TestOnlyAConfirmedAccountGetsAResetLink(t *testing.T) {
	f := newFixture(t)
	f.confirmed(t, email)
	if _, err := f.accounts.Register(context.Background(), password.Registration{Email: "new@example.org", Password: secret}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	f.request(t, "nobody@example.org")
	f.request(t, "new@example.org")
	if len(f.mailer.resets) != 0 {
		t.Fatalf("got reset emails %v, want none", f.mailer.resets)
	}
	f.request(t, strings.ToUpper(email))
	if len(f.mailer.resets) != 1 || f.mailer.resets[0].to != email || f.mailer.resets[0].locale != "fr" {
		t.Fatalf("got reset emails %v, want one to %s in fr", f.mailer.resets, email)
	}
	token := f.mailer.resets[0].token
	if n := f.countRows(t, "SELECT count(*) FROM password_resets WHERE token_hash = $1", f.secrets.HashToken(token)); n != 1 {
		t.Errorf("got %d rows with the hash of the token, want 1", n)
	}
	for _, private := range []string{"nobody@", "new@", "example.org", token} {
		if strings.Contains(strings.ToLower(f.logs.String()), strings.ToLower(private)) {
			t.Errorf("the log holds %q: %s", private, f.logs)
		}
	}
}

func TestAResetRequestRefusesWhatIsNoAddress(t *testing.T) {
	f := newFixture(t)
	for _, address := range []string{"", strings.Repeat("a", 260), "a\x00b@example.org"} {
		var invalid password.ValidationError
		if err := f.accounts.RequestPasswordReset(context.Background(), address, "en"); !errors.As(err, &invalid) {
			t.Errorf("address %q: got %v, want a ValidationError", address, err)
		}
	}
}

func TestAResetLinkThatCannotBeSentIsLoggedWithoutTheAddress(t *testing.T) {
	f := newFixture(t)
	f.confirmed(t, email)
	f.mailer.err = errors.New("mail: SMTP reply 451")

	f.request(t, email)
	logs := f.logs.String()
	if !strings.Contains(logs, "password reset email not sent") || strings.Contains(logs, email) {
		t.Errorf("unexpected log: %s", logs)
	}
}

func TestAResetLinkWorksOnce(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	user := f.confirmed(t, email)
	token := f.resetToken(t, email)

	got, err := f.accounts.ResetPassword(ctx, token, newSecret)
	if err != nil || got.ID != user.ID || got.Email != email {
		t.Fatalf("got user %+v and %v", got, err)
	}
	if _, err := f.accounts.ResetPassword(ctx, token, newSecret+"!"); !errors.Is(err, password.ErrInvalidResetToken) {
		t.Errorf("second use: got %v, want ErrInvalidResetToken", err)
	}
	if _, err := f.accounts.Authenticate(ctx, email, newSecret); err != nil {
		t.Errorf("new password: %v", err)
	}
	if _, err := f.accounts.Authenticate(ctx, email, secret); !errors.Is(err, password.ErrWrongCredentials) {
		t.Errorf("former password: got %v, want ErrWrongCredentials", err)
	}
	if strings.Contains(f.logs.String(), newSecret) || strings.Contains(f.logs.String(), token) {
		t.Errorf("the log holds a secret: %s", f.logs)
	}
}

func TestAResetLinkExpiresAndIsReplacedByTheNextOne(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.confirmed(t, email)

	first := f.resetToken(t, email)
	second := f.resetToken(t, email)
	if _, err := f.accounts.ResetPassword(ctx, first, newSecret); !errors.Is(err, password.ErrInvalidResetToken) {
		t.Errorf("replaced link: got %v, want ErrInvalidResetToken", err)
	}
	f.clock.Advance(resetTTL)
	if _, err := f.accounts.ResetPassword(ctx, second, newSecret); !errors.Is(err, password.ErrInvalidResetToken) {
		t.Errorf("expired link: got %v, want ErrInvalidResetToken", err)
	}
	for _, token := range []string{"", "unknown", strings.Repeat("x", 300)} {
		if _, err := f.accounts.ResetPassword(ctx, token, newSecret); !errors.Is(err, password.ErrInvalidResetToken) {
			t.Errorf("token %.10q: got %v, want ErrInvalidResetToken", token, err)
		}
	}
	if _, err := f.accounts.Authenticate(ctx, email, secret); err != nil {
		t.Errorf("the password changed: %v", err)
	}
}

func TestAWeakNewPasswordLeavesTheLinkUsable(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.confirmed(t, email)
	token := f.resetToken(t, email)

	for _, weak := range []string{"", "short", strings.Repeat("p", 129)} {
		var invalid password.ValidationError
		if _, err := f.accounts.ResetPassword(ctx, token, weak); !errors.As(err, &invalid) {
			t.Errorf("got %v, want a ValidationError", err)
		}
	}
	if _, err := f.accounts.ResetPassword(ctx, token, newSecret); err != nil {
		t.Errorf("ResetPassword: %v", err)
	}
}

// Everything that is open for the account is closed, and what protects it stays.
func TestAResetClosesEverythingAndKeepsTheSecondFactor(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	user := f.confirmed(t, email)
	other := f.confirmed(t, "grace@example.org")
	for i, id := range []uuid.UUID{user.ID, other.ID} {
		hash := f.secrets.HashToken(fmt.Sprintf("seed-%d", i))
		f.exec(t, `INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_used_at)
			VALUES ($1, $2, $3, now() + interval '1 day', now(), now())`, uuid.NewV7().String(), id.String(), hash)
		f.exec(t, `INSERT INTO login_challenges (id, token_hash, user_id, expires_at) VALUES ($1, $2, $3, now())`,
			uuid.NewV7().String(), hash, id.String())
		f.exec(t, `INSERT INTO webauthn_ceremonies (user_id, rp_id, kind, binding_hash, session_data, expires_at)
			VALUES ($1, 'localhost', 'second_step', $2, '{}', now())`, id.String(), hash)
		f.exec(t, `INSERT INTO totp_credentials (user_id, secret_sealed, key_id, created_at, confirmed_at)
			VALUES ($1, $2, 'k', now(), now())`, id.String(), hash)
		f.exec(t, `INSERT INTO recovery_codes (id, user_id, code_hash, created_at) VALUES ($1, $2, $3, now())`,
			uuid.NewV7().String(), id.String(), hash)
		f.exec(t, `INSERT INTO staff_roles (user_id, role) VALUES ($1, 'support')`, id.String())
		f.exec(t, `INSERT INTO enrolment_challenges (user_id, token_hash, code_hash, attempts_since, sends_since, expires_at)
			VALUES ($1, $2, $2, now(), now(), now())`, id.String(), hash)
	}
	token := f.resetToken(t, email)

	if _, err := f.accounts.ResetPassword(ctx, token, newSecret); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	for table, kept := range map[string]int{
		"sessions": 0, "login_challenges": 0, "webauthn_ceremonies": 0,
		"enrolment_challenges": 0, "totp_credentials": 1, "recovery_codes": 1, "staff_roles": 1,
	} {
		query := "SELECT count(*) FROM " + table + " WHERE user_id = $1"
		if n := f.countRows(t, query, user.ID.String()); n != kept {
			t.Errorf("%s of the account: got %d rows, want %d", table, n, kept)
		}
		if n := f.countRows(t, query, other.ID.String()); n != 1 {
			t.Errorf("%s of another account: got %d rows, want 1", table, n)
		}
	}
	required, err := f.store.HasSecondFactor(ctx, user.ID)
	if err != nil || !required {
		t.Errorf("got second factor %t, %v, want it still asked for", required, err)
	}
}

func TestAResetDropsAnEnrolmentThatWasNotConfirmed(t *testing.T) {
	f := newFixture(t)
	user := f.confirmed(t, email)
	f.exec(t, `INSERT INTO totp_credentials (user_id, secret_sealed, key_id, created_at) VALUES ($1, '\x01', 'k', now())`,
		user.ID.String())

	if _, err := f.accounts.ResetPassword(context.Background(), f.resetToken(t, email), newSecret); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if n := f.countRows(t, "SELECT count(*) FROM totp_credentials"); n != 0 {
		t.Errorf("got %d pending secrets, want 0", n)
	}
}

// The e-mail code of a first enrollment and a reset link together would give a staff account to
// whoever reads its mailbox.
func TestStaffWithoutTOTPGetNoResetLink(t *testing.T) {
	f := newFixture(t)
	user := f.confirmed(t, email)
	f.exec(t, `INSERT INTO staff_roles (user_id, role) VALUES ($1, 'support')`, user.ID.String())
	// A passkey does not spare a member of the staff the enrollment of a TOTP.
	f.exec(t, `INSERT INTO webauthn_credentials (id, user_id, rp_id, credential_id, public_key, sign_count, transports, aaguid,
			attestation_type, backup_eligible, backup_state, name)
		VALUES ($1, $2, 'localhost', '\x01', '\x01', 0, '{}', $1, 'none', false, false, 'key')`, uuid.NewV7().String(), user.ID.String())

	f.request(t, email)

	if n := f.countRows(t, "SELECT count(*) FROM password_resets"); n != 0 {
		t.Errorf("got %d resets, want 0", n)
	}
	if n := len(f.mailer.resets); n != 0 {
		t.Errorf("got %d e-mails, want 0", n)
	}
}

func TestAResetLinkIsRefusedOnceTheAccountIsStaffWithoutTOTP(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	user := f.confirmed(t, email)
	token := f.resetToken(t, email)
	f.exec(t, `INSERT INTO staff_roles (user_id, role) VALUES ($1, 'support')`, user.ID.String())

	if _, err := f.accounts.ResetPassword(ctx, token, newSecret); !errors.Is(err, password.ErrInvalidResetToken) {
		t.Errorf("got %v, want ErrInvalidResetToken", err)
	}
	if _, err := f.accounts.Authenticate(ctx, email, secret); err != nil {
		t.Errorf("Authenticate with the former password: %v", err)
	}
	_, err := f.store.ResetPassword(ctx, f.secrets.HashToken(token), "hash", f.clock.Now())
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("store: got %v, want ErrNotFound", err)
	}

	// Revoked, the account is an ordinary one again.
	f.exec(t, `DELETE FROM staff_roles WHERE user_id = $1`, user.ID.String())
	if _, err := f.accounts.ResetPassword(ctx, token, newSecret); err != nil {
		t.Errorf("ResetPassword once revoked: %v", err)
	}
}

// A sign-in that read the password before a reset must not stay open after it.
func TestUnchangedSeesAResetSinceTheSignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.confirmed(t, email)
	user, err := f.accounts.Authenticate(ctx, email, secret)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if err := f.accounts.Unchanged(ctx, user); err != nil {
		t.Fatalf("Unchanged before the reset: %v", err)
	}
	if _, err := f.accounts.ResetPassword(ctx, f.resetToken(t, email), newSecret); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if err := f.accounts.Unchanged(ctx, user); !errors.Is(err, password.ErrWrongCredentials) {
		t.Errorf("got %v, want ErrWrongCredentials", err)
	}
}
