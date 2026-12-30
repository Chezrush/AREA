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

// AuthLimits protects registration, confirmation, login and the runs started by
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

// attempt is one registration, confirmation or login that the limits let through.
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
func (l AuthLimits) allow(ctx context.Context, operation string, limit AttemptLimit, email string) (attempt, error) {
	addr, _ := ctx.Value(clientAddrKey{}).(netip.Addr)
	// Keys hold a digest: no address is stored, and their length is bounded.
	digest := hex.EncodeToString(crypto.Digest([]byte(strings.ToLower(email))))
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
	a := attempt{limits: l, operation: operation, addr: addr, rules: []ratelimit.Rule{
		{Key: prefix + "ip:" + network(addr), Limit: limit.PerIP, Window: limit.Window},
		{Key: prefix + "account:" + account, Limit: limit.PerAccount, Window: limit.Window},
	}}
	if limit.PerEmail > 0 {
		a.rules = append(a.rules, ratelimit.Rule{Key: prefix + "email:" + digest, Limit: limit.PerEmail, Window: limit.EmailWindow})
	}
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
		a.log(ctx, refused, slog.Float64("retry_after_s", wait.Seconds()))
		return a, refused
	}
	return a, nil
}

const (
	operationLogin          = "login"
	operationReauthenticate = "reauthenticate"
	operationSecondStep     = "second_step"
	operationRegister       = "register"
	operationConfirm        = "confirm"
)

// done logs the outcome of the attempt. A password check (login or
// re-authentication) that did not fail on its credentials is given back: only failures count. A caller who left before the
// answer keeps its attempt, or leaving early would be a way around the limit.
func (a attempt) done(ctx context.Context, err error, attrs ...slog.Attr) {
	a.log(ctx, err, attrs...)
	if len(a.rules) == 0 || (a.operation != operationLogin && a.operation != operationReauthenticate) || ctx.Err() != nil || (err != nil && apperr.From(err).Code == apperr.AuthInvalidCredentials) {
		return
	}
	if err := a.limits.Limiter.Refund(ctx, a.rules...); err != nil {
		a.limits.Logger.WarnContext(ctx, "attempt not refunded", slog.String("operation", a.operation), slog.Any("error", err))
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
