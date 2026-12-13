// Package egress builds the HTTP client that calls third parties (contract
// §§ 6 and 17).
//
// A URL may come from a user, so the client protects the private network of the
// product against server-side request forgery:
//
//   - only a public address is dialed. The check is made on the resolved
//     address, at connection time, so that a name cannot point inside;
//   - the proxy variables are ignored: a proxy would resolve the name and dial
//     by itself, past the check;
//   - a redirect is handed back to the caller, never followed;
//   - an exchange has a deadline, a response body a maximum size, and response
//     headers a fixed one.
//
// Two limits: the public address of the host itself is public like any other,
// and an IPv6-only network that reaches IPv4 through NAT64 is not supported.
//
// No setting lifts the address check. Code that calls a third party receives its
// *http.Client from its caller, so that a test can give it the client of a local
// fake server instead. A library that takes a client (oauth2.HTTPClient,
// oidc.ClientContext) is given this one: a new client built only from its
// Transport keeps the address check and the size limit, but loses the deadline
// and follows redirects.
//
// An error of Do quotes the URL of the request, and a refusal the resolved
// address. A caller whose URL is a secret, such as a webhook, must not log that
// error as it is, and none of it is meant to be shown to a user.
package egress

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

var (
	// ErrForbiddenAddress is the error of a request whose host has no public
	// address. Retrying it is useless.
	ErrForbiddenAddress = errors.New("egress: the address is not a public one")
	// ErrResponseTooLarge is the error of reading a response body past the limit.
	ErrResponseTooLarge = errors.New("egress: the response body is over the limit")
)

// maxHeaderBytes is not part of Config: no provider needs more, and net/http
// would otherwise accept 10 MiB of headers before the body limit applies.
const maxHeaderBytes = 64 << 10

// Config bounds the requests of a client. Both values are required: a service
// reads its own from its environment.
type Config struct {
	// Timeout covers a whole exchange, from the connection to the last byte of
	// the response body. The context of a request can only shorten it.
	Timeout time.Duration
	// MaxResponseBytes is the longest response body that can be read, counted
	// after transparent decompression.
	MaxResponseBytes int64
}

// New returns a client for calls to third parties. It is safe for concurrent
// use and meant to be shared, as it keeps the connections.
func New(cfg Config) (*http.Client, error) {
	return newClient(cfg, public)
}

// newClient takes the address rule as an argument for the tests of this package
// only, which have to serve on loopback.
func newClient(cfg Config, allowed func(netip.Addr) bool) (*http.Client, error) {
	if cfg.Timeout <= 0 || cfg.MaxResponseBytes <= 0 {
		return nil, errors.New("egress: the timeout and the maximum response size must be positive")
	}
	// The dial of net/http outlives a cancelled request, hence its own timeout.
	dialer := &net.Dialer{Timeout: cfg.Timeout, Control: control(allowed)}
	return &http.Client{
		Timeout: cfg.Timeout,
		Transport: limitedTransport{
			max: cfg.MaxResponseBytes,
			next: &http.Transport{
				Proxy:                  nil, // see the package comment
				DialContext:            dialer.DialContext,
				ForceAttemptHTTP2:      true, // off by default once DialContext is set
				TLSHandshakeTimeout:    cfg.Timeout,
				MaxResponseHeaderBytes: maxHeaderBytes,
				// The pool settings of http.DefaultTransport.
				MaxIdleConns:    100,
				IdleConnTimeout: 90 * time.Second,
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

// control runs once the name is resolved and before the connection is made, for
// every address that the dialer tries.
func control(allowed func(netip.Addr) bool) func(string, string, syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrForbiddenAddress, err)
		}
		if !allowed(target.Addr()) {
			return fmt.Errorf("%w: %s", ErrForbiddenAddress, target.Addr())
		}
		return nil
	}
}

// limitedTransport bounds the body of every response.
type limitedTransport struct {
	next *http.Transport
	max  int64
}

// CloseIdleConnections lets http.Client.CloseIdleConnections reach the pool.
func (t limitedTransport) CloseIdleConnections() { t.next.CloseIdleConnections() }

func (t limitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	resp.Body = limitedBody{http.MaxBytesReader(nil, resp.Body, t.max)}
	return resp, nil
}

// limitedBody renames the error of http.MaxBytesReader, which speaks of a
// request.
type limitedBody struct{ io.ReadCloser }

func (b limitedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		err = ErrResponseTooLarge
	}
	return n, err
}
