package httpapi

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Limiter counts attempts against rules.
type Limiter interface {
	Take(ctx context.Context, rules ...ratelimit.Rule) (time.Duration, error)
	Refund(ctx context.Context, rules ...ratelimit.Rule) error
	Clear(ctx context.Context, keys ...string) error
}

// AttemptLimit bounds the attempts of one operation during a window.
type AttemptLimit struct {
	PerAccount int
	PerIP      int
	Window     time.Duration
	// PerEmail bounds the attempts on one email address from every IP address
	// together, during EmailWindow. Zero sets no such bound.
	PerEmail    int
	EmailWindow time.Duration
}

// AuthLimits protects registration, confirmation, login, the second factor and the runs started by
// hand against repeated attempts.
type AuthLimits struct {
	Limiter Limiter
	// Login counts failed logins only, re-authentications included. PerAccount is per email address and IP
	// address together, so that one address cannot keep the owner of an account
	// out. PerEmail bounds guessing from many addresses; keep it high, since
	// whoever fills it makes the owner wait too.
	Login AttemptLimit
	// Register counts every registration. PerAccount is per email address.
	Register AttemptLimit
	// Confirm counts every confirmation. PerAccount is per confirmation token.
	Confirm AttemptLimit
	// SecondStep bounds the second step of a sign-in. PerIP counts failed second steps. The second
	// step names a challenge and not an account, so the accounts are bounded where their email
	// address is known: by the login challenges given out, five tries each. PerAccount counts them per
	// email address and IP address together, PerEmail from every IP address together. A passed second
	// step gives its challenge back.
	SecondStep AttemptLimit
	// TOTPConfirm counts failed confirmations of an authenticator application. PerAccount is per
	// user, from every IP address together.
	TOTPConfirm AttemptLimit
	// PasswordReset counts every request for a reset link, apart from the logins, so that a user
	// whom those block can still ask for one. PerAccount is per email address.
	PasswordReset AttemptLimit
	// PasswordResetConfirm counts every use of a reset link, per IP address alone.
	PasswordResetConfirm AttemptLimit
	// Runs counts the runs that a signed-in user starts by hand.
	Runs UserLimit
	// TrustedProxyHops is the number of reverse proxies that each append to
	// X-Forwarded-For in front of the gateway. Zero ignores the header.
	TrustedProxyHops int
	Logger           *slog.Logger
}

type clientAddrKey struct{}

// clientAddress keeps the address of the caller in the context of the request,
// for the strict handlers, which do not see the request.
func clientAddress(hops int, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientAddrKey{}, clientAddr(r, hops))))
	})
}

// clientAddr reads X-Forwarded-For from the right: the last hops entries were
// written by our own proxies, and whatever is left of them may come from the
// caller. When the header does not hold what the proxies should have written,
// the peer of the connection is the only address to trust.
func clientAddr(r *http.Request, hops int) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, _ := netip.ParseAddr(host)
	if values := r.Header.Values("X-Forwarded-For"); hops > 0 && len(values) > 0 {
		chain := strings.Split(strings.Join(values, ","), ",")
		if len(chain) >= hops {
			if forwarded, err := netip.ParseAddr(strings.TrimSpace(chain[len(chain)-hops])); err == nil {
				return forwarded.Unmap()
			}
		}
	}
	return peer.Unmap()
}

// network is what the limits count as one caller: an IPv4 address, or the /64 of
// an IPv6 one, since a single host usually has all of it.
func network(addr netip.Addr) string {
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

// attempt is one authentication operation that the limits let through.
type attempt struct {
	limits    AuthLimits
	operation string
	addr      netip.Addr
	rules     []ratelimit.Rule
	success   string // outcome to log when the attempt did not fail, "success" when empty
}

// allow counts an attempt on email, or refuses it with auth.rate_limited. It
// answers the same whether or not the address has an account. When the counters
// cannot be reached the attempt is let through: losing Redis must not stop
// everybody from logging in.
func (l AuthLimits) allow(ctx context.Context, operation string, limit AttemptLimit, email string, attrs ...slog.Attr) (attempt, error) {
	addr := callerAddr(ctx)
	digest := emailDigest(email)
	account := digest
	// A password guessed on a session counts with the ones guessed at the login.
	bucket := operation
	if operation == operationReauthenticate {
		bucket = operationLogin
	}
	prefix := "ratelimit:" + bucket + ":"
	if bucket == operationLogin {
		account = network(addr) + ":" + digest
	}
	rules := []ratelimit.Rule{
		{Key: prefix + "ip:" + network(addr), Limit: limit.PerIP, Window: limit.Window},
		{Key: prefix + "account:" + account, Limit: limit.PerAccount, Window: limit.Window},
	}
	if limit.PerEmail > 0 {
		rules = append(rules, ratelimit.Rule{Key: prefix + "email:" + digest, Limit: limit.PerEmail, Window: limit.EmailWindow})
	}
	return l.take(ctx, operation, rules, attrs...)
}

// challengeRules are the counters of the login challenges of one account.
func (l AuthLimits) challengeRules(addr netip.Addr, email string) []ratelimit.Rule {
	digest := emailDigest(email)
	return []ratelimit.Rule{
		{Key: "ratelimit:challenge:account:" + network(addr) + ":" + digest, Limit: l.SecondStep.PerAccount, Window: l.SecondStep.Window},
		{Key: "ratelimit:challenge:email:" + digest, Limit: l.SecondStep.PerEmail, Window: l.SecondStep.EmailWindow},
	}
}

// allowChallenge counts a login challenge before it is given to the caller, who has the password.
func (l AuthLimits) allowChallenge(ctx context.Context, email string, attrs ...slog.Attr) error {
	_, err := l.take(ctx, operationChallenge, l.challengeRules(callerAddr(ctx), email), attrs...)
	return err
}

// returnChallenge gives back the challenge that a passed second step used.
func (l AuthLimits) returnChallenge(ctx context.Context, email string) {
	if err := l.Limiter.Refund(ctx, l.challengeRules(callerAddr(ctx), email)...); err != nil {
		l.Logger.WarnContext(ctx, "attempt not refunded", slog.String("operation", operationChallenge), slog.Any("error", err))
	}
}

// allowSecondStep counts a second step, of which only the address of the caller is known.
func (l AuthLimits) allowSecondStep(ctx context.Context) (attempt, error) {
	return l.take(ctx, operationSecondStep, []ratelimit.Rule{
		{Key: "ratelimit:second_step:ip:" + network(callerAddr(ctx)), Limit: l.SecondStep.PerIP, Window: l.SecondStep.Window},
	})
}

// allowEnrolment counts a step of a first enrolment of the staff, of which only the address of
// the caller is known: it takes the address limit of the second step, with its own counter.
func (l AuthLimits) allowEnrolment(ctx context.Context) (attempt, error) {
	return l.take(ctx, operationEnrolment, []ratelimit.Rule{
		{Key: "ratelimit:staff_enrolment:ip:" + network(callerAddr(ctx)), Limit: l.SecondStep.PerIP, Window: l.SecondStep.Window},
	})
}

// allowTOTPConfirm counts a confirmation of an authenticator application by the user of a session.
func (l AuthLimits) allowTOTPConfirm(ctx context.Context, userID string) (attempt, error) {
	return l.take(ctx, operationTOTPConfirm, []ratelimit.Rule{
		{Key: "ratelimit:totp_confirm:ip:" + network(callerAddr(ctx)), Limit: l.TOTPConfirm.PerIP, Window: l.TOTPConfirm.Window},
		{Key: "ratelimit:totp_confirm:account:" + userID, Limit: l.TOTPConfirm.PerAccount, Window: l.TOTPConfirm.Window},
	}, slog.String("user_id", userID))
}

// allowResetConfirm counts a use of a reset link, of which only the address of the caller is known.
func (l AuthLimits) allowResetConfirm(ctx context.Context) (attempt, error) {
	return l.take(ctx, operationResetConfirm, []ratelimit.Rule{
		{Key: "ratelimit:password_reset_confirm:ip:" + network(callerAddr(ctx)), Limit: l.PasswordResetConfirm.PerIP, Window: l.PasswordResetConfirm.Window},
	})
}

// forgetFailedLogins clears the failed logins of an email address whose password was reset: from
// every address together, and from this one. Those of other addresses end with their window.
func (l AuthLimits) forgetFailedLogins(ctx context.Context, email string) {
	digest := emailDigest(email)
	err := l.Limiter.Clear(ctx,
		"ratelimit:login:account:"+network(callerAddr(ctx))+":"+digest,
		"ratelimit:login:email:"+digest)
	if err != nil {
		l.Logger.WarnContext(ctx, "failed logins not cleared", slog.Any("error", err))
	}
}

func callerAddr(ctx context.Context) netip.Addr {
	addr, _ := ctx.Value(clientAddrKey{}).(netip.Addr)
	return addr
}

// emailDigest names an account in a key: no address is stored, and the length is bounded.
func emailDigest(email string) string {
	return hex.EncodeToString(crypto.Digest([]byte(strings.ToLower(email))))
}

// take counts one attempt against rules, or refuses it. attrs name the account, when it is known, in
// the line of a refusal.
func (l AuthLimits) take(ctx context.Context, operation string, rules []ratelimit.Rule, attrs ...slog.Attr) (attempt, error) {
	a := attempt{limits: l, operation: operation, addr: callerAddr(ctx), rules: rules}
	wait, err := l.Limiter.Take(ctx, a.rules...)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return a, ctx.Err()
		}
		// Nothing was counted, so there is nothing to give back.
		a.rules = nil
		l.Logger.ErrorContext(ctx, "rate limit not enforced", slog.String("operation", operation), slog.Any("error", err))
		return a, nil
	}
	if wait > 0 {
		refused := apperr.New(apperr.AuthRateLimited, "Too many attempts, try again later.")
		refused.RetryAfter = wait
		a.log(ctx, refused, append(attrs, slog.Float64("retry_after_s", wait.Seconds()))...)
		return a, refused
	}
	return a, nil
}

const (
	operationLogin          = "login"
	operationReauthenticate = "reauthenticate"
	operationSecondStep     = "second_step"
	operationChallenge      = "second_step_challenge"
	operationTOTPConfirm    = "totp_confirm"
	operationEnrolment      = "staff_enrolment"
	operationRegister       = "register"
	operationConfirm        = "confirm"
	operationReset          = "password_reset"
	operationResetConfirm   = "password_reset_confirm"
)

// done logs the outcome of the attempt. A check of a password, of a code or of a passkey that did not
// fail on what the caller gave is given back: only failures count. Registrations, confirmations of an
// email address and password resets all count. A caller who left before the answer keeps its attempt, or leaving early
// would be a way around the limit.
func (a attempt) done(ctx context.Context, err error, attrs ...slog.Attr) {
	a.log(ctx, err, attrs...)
	switch a.operation {
	case operationRegister, operationConfirm, operationReset, operationResetConfirm:
		return
	}
	if failedProof(err) {
		return
	}
	a.giveBack(ctx)
}

// giveBack uncounts the attempt.
func (a attempt) giveBack(ctx context.Context) {
	if len(a.rules) == 0 || ctx.Err() != nil {
		return
	}
	if err := a.limits.Limiter.Refund(ctx, a.rules...); err != nil {
		a.limits.Logger.WarnContext(ctx, "attempt not refunded", slog.String("operation", a.operation), slog.Any("error", err))
	}
}

// failedProof says whether err refuses a password, a code or a login challenge.
func failedProof(err error) bool {
	if err == nil {
		return false
	}
	switch apperr.From(err).Code {
	case apperr.AuthInvalidCredentials, apperr.AuthInvalidSecondStep, apperr.AuthChallengeExpired:
		return true
	default:
		return false
	}
}

// log writes the line of an attempt. It names neither the password nor the
// email address (code contract, section 16).
func (a attempt) log(ctx context.Context, err error, attrs ...slog.Attr) {
	outcome, level := cmp.Or(a.success, "success"), slog.LevelInfo
	if err != nil {
		outcome = string(apperr.From(err).Code)
		if outcome == string(apperr.AuthRateLimited) {
			level = slog.LevelWarn
		}
	}
	a.limits.Logger.LogAttrs(ctx, level, "authentication attempt", append([]slog.Attr{
		slog.String("operation", a.operation),
		slog.String("client_ip", a.addr.String()),
		slog.String("outcome", outcome),
	}, attrs...)...)
}
