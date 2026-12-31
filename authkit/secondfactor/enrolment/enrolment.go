// Package enrolment is the first sign-in of a member of the staff who has no TOTP yet (ADR 0027).
// A right password gives no session and does not let a phone be registered: a code is sent by
// e-mail, the code allows the enrollment of an authenticator application, and the confirmed
// enrollment gives the recovery codes and the session.
package enrolment

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"
)

// The limits of a challenge. The e-mail code lasts Lifetime; once accepted, the enrollment has
// Lifetime again, and no new code replaces the challenge. MaxAttempts counts the codes tried on the challenges of an account over Lifetime.
const (
	Lifetime    = 10 * time.Minute
	MaxAttempts = 5
)

// The limits of the e-mails of one account: one code every MinDelay, MaxSends during SendWindow.
const (
	MinDelay   = time.Minute
	MaxSends   = 5
	SendWindow = time.Hour
)

const (
	codeModulo = 1_000_000
	// codeCeiling is the largest multiple of codeModulo that a uint32 holds: values from it on
	// are drawn again, so that every code is as likely.
	codeCeiling = 4_294 * codeModulo
)

// Errors of the use cases.
var (
	// ErrExpired means that the challenge is unknown, expired, used, replaced or has had too many
	// attempts: the password has to be given again.
	ErrExpired = errors.New("enrolment: the challenge is over")
	// ErrWrongCode refuses an e-mail code that is not the one sent.
	ErrWrongCode = errors.New("enrolment: the e-mail code is not valid")
	// ErrNotStarted means that the e-mail code of the challenge has not been accepted yet.
	ErrNotStarted = errors.New("enrolment: there is no enrolment to confirm")
	// ErrHeld refuses a new code for now. The error is a HeldError, which says how long.
	ErrHeld = errors.New("enrolment: no new code yet")
	// ErrCodeNotSent means that the e-mail could not be sent: signing in again sends another.
	ErrCodeNotSent = errors.New("enrolment: the e-mail code was not sent")
)

// HeldError refuses a new code: too many codes tried or sent, one sent too recently, or an
// enrollment already under way. It matches ErrHeld.
type HeldError struct{ RetryAfter time.Duration }

func (e HeldError) Error() string { return ErrHeld.Error() }

// Is matches ErrHeld.
func (e HeldError) Is(target error) bool { return target == ErrHeld }

// Store is what the enrollment uses.
type Store interface {
	storage.EnrolmentChallenges
	// Roles returns the platform roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
}

// Secrets makes the tokens, their digests and the random bytes of the codes.
type Secrets interface {
	verification.Secrets
	RandomBytes(n int) []byte
}

// Mailer sends the code. Its errors must not name the recipient: they are logged.
type Mailer interface {
	SendEnrolmentCode(ctx context.Context, to, locale, code string) error
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Enrolments runs the use cases.
type Enrolments struct {
	store         Store
	authenticator *totp.Authenticator
	sessions      *session.Sessions
	secrets       Secrets
	mailer        Mailer
	clock         Clock
	sendTimeout   time.Duration
	logger        *slog.Logger
}

// New returns the use cases. sendTimeout bounds one e-mail.
func New(store Store, authenticator *totp.Authenticator, sessions *session.Sessions, secrets Secrets, mailer Mailer, clock Clock, sendTimeout time.Duration, logger *slog.Logger) *Enrolments {
	return &Enrolments{
		store: store, authenticator: authenticator, sessions: sessions, secrets: secrets,
		mailer: mailer, clock: clock, sendTimeout: sendTimeout, logger: logger,
	}
}

// Required says whether the account has to enroll before it gets a session: it is a member of the
// staff and has no confirmed TOTP, whatever other factor it has.
func (e *Enrolments) Required(ctx context.Context, userID uuid.UUID) (bool, error) {
	roles, err := e.store.Roles(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("enrolment: %w", err)
	}
	if !(principal.Principal{UserID: userID, Roles: roles}).Staff() {
		return false, nil
	}
	status, err := e.authenticator.Status(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("enrolment: %w", err)
	}
	return !status.Enabled, nil
}

// Challenge is an enrollment that waits for the e-mail code.
type Challenge struct {
	Token     string // the secret of the client, given only here
	ExpiresAt time.Time
}

// Start is called once the password of an account that has to enroll is right. It sends a new
// code and ends the former challenge of the account, within the limits of the account. A live
// challenge whose code was accepted is kept: whoever knows the password cannot interrupt it.
// backOffice is what the sign-in asked for: the session of Confirm is of that kind.
func (e *Enrolments) Start(ctx context.Context, user storage.User, backOffice bool) (*Challenge, error) {
	token := verification.New(e.secrets)
	code := e.newCode()
	now := e.clock.Now()
	challenge := &Challenge{Token: token.Value, ExpiresAt: now.Add(Lifetime)}
	locale, err := e.store.CreateEnrolmentChallenge(ctx, storage.NewEnrolmentChallenge{
		UserID: user.ID, TokenHash: token.Hash, CodeHash: e.codeHash(token.Value, code),
		CreatedAt: now, ExpiresAt: challenge.ExpiresAt, BackOffice: backOffice,
	}, storage.EnrolmentLimits{
		MaxAttempts: MaxAttempts, AttemptWindow: Lifetime,
		MinDelay: MinDelay, MaxSends: MaxSends, SendWindow: SendWindow,
	})
	if held, ok := errors.AsType[storage.EnrolmentHeldError](err); ok {
		e.logger.WarnContext(ctx, "enrolment.held", slog.String("user_id", user.ID.String()))
		return nil, HeldError{RetryAfter: held.RetryAt.Sub(now)}
	}
	if err != nil {
		return nil, fmt.Errorf("enrolment: %w", err)
	}
	sendCtx, cancel := context.WithTimeout(ctx, e.sendTimeout)
	defer cancel()
	if err := e.mailer.SendEnrolmentCode(sendCtx, user.Email, locale, code); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCodeNotSent, err)
	}
	e.logger.InfoContext(ctx, "enrolment.code_sent", slog.String("user_id", user.ID.String()))
	return challenge, nil
}

// Begin uses the e-mail code and starts the enrollment of an authenticator application, whose
// secret is returned this once. The code works once, even if the answer is lost.
func (e *Enrolments) Begin(ctx context.Context, token, code string) (totp.Enrolment, error) {
	if !verification.Plausible(token) {
		return totp.Enrolment{}, ErrExpired
	}
	now := e.clock.Now()
	challenge, err := e.store.TryEnrolmentCode(ctx, e.secrets.HashToken(token),
		e.codeHash(token, strings.TrimSpace(code)), now, now.Add(Lifetime), MaxAttempts)
	if errors.Is(err, storage.ErrNotFound) {
		return totp.Enrolment{}, ErrExpired
	}
	if err != nil {
		return totp.Enrolment{}, fmt.Errorf("enrolment: %w", err)
	}
	if !challenge.Verified {
		e.logger.WarnContext(ctx, "enrolment.refused", slog.String("user_id", challenge.User.ID.String()))
		return totp.Enrolment{}, ErrWrongCode
	}
	enrolment, err := e.authenticator.Start(ctx, challenge.User.ID, challenge.User.Email)
	if errors.Is(err, totp.ErrAlreadyEnabled) {
		return totp.Enrolment{}, ErrExpired // enrolled meanwhile: sign in again
	}
	if err != nil {
		return totp.Enrolment{}, fmt.Errorf("enrolment: %w", err)
	}
	return enrolment, nil
}

// Completed is the end of an enrollment.
type Completed struct {
	session.Opened

	User          storage.User
	SecondFactor  session.SecondFactor
	RecoveryCodes []string // given this once
}

// Confirm ends the enrollment of a challenge whose e-mail code was accepted, with a code of the
// application, and opens a session of two steps.
func (e *Enrolments) Confirm(ctx context.Context, token, code string) (Completed, error) {
	if !verification.Plausible(token) {
		return Completed{}, ErrExpired
	}
	now := e.clock.Now()
	hash := e.secrets.HashToken(token)
	challenge, err := e.store.EnrolmentChallenge(ctx, hash, now)
	if errors.Is(err, storage.ErrNotFound) {
		return Completed{}, ErrExpired
	}
	if err != nil {
		return Completed{}, fmt.Errorf("enrolment: %w", err)
	}
	if !challenge.Verified {
		return Completed{}, ErrNotStarted
	}
	// Before TOTP is enabled: refused after it, the account would keep a factor whose recovery
	// codes nobody was given.
	if challenge.BackOffice {
		roles, err := e.store.Roles(ctx, challenge.User.ID)
		if err != nil {
			return Completed{}, fmt.Errorf("enrolment: %w", err)
		}
		if !(principal.Principal{UserID: challenge.User.ID, Roles: roles}).Staff() {
			return Completed{}, ErrExpired
		}
	}
	// The pending secret is confirmed once, so one call at most gets past this.
	codes, err := e.authenticator.Confirm(ctx, challenge.User.ID, code)
	if errors.Is(err, totp.ErrAlreadyEnabled) || errors.Is(err, totp.ErrNotEnrolled) {
		return Completed{}, ErrExpired
	}
	if err != nil {
		return Completed{}, fmt.Errorf("enrolment: %w", err)
	}
	// No session opened before the enrollment survives it.
	if err := e.store.EndEnrolment(ctx, challenge.User.ID, hash); err != nil {
		return Completed{}, fmt.Errorf("enrolment: %w", err)
	}
	completed := Completed{
		User: challenge.User, RecoveryCodes: codes,
		SecondFactor: session.SecondFactor{Method: session.TOTP, At: now},
	}
	completed.Opened, err = e.sessions.Open(ctx, session.Opening{
		UserID: challenge.User.ID, BackOffice: challenge.BackOffice, SecondFactor: &completed.SecondFactor,
	})
	if errors.Is(err, session.ErrBackOfficeRefused) {
		return Completed{}, ErrExpired // the role was removed meanwhile
	}
	if err != nil {
		return Completed{}, fmt.Errorf("enrolment: %w", err)
	}
	return completed, nil
}

// newCode draws a code of six digits.
func (e *Enrolments) newCode() string {
	for {
		if n := binary.BigEndian.Uint32(e.secrets.RandomBytes(4)); n < codeCeiling {
			return fmt.Sprintf("%06d", n%codeModulo)
		}
	}
}

// codeHash is bound to the token of the challenge, which is not stored: six digits alone would be
// found from a copy of the database.
func (e *Enrolments) codeHash(token, code string) []byte {
	return e.secrets.HashToken(token + ":" + code)
}
