package egress

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var config = Config{Timeout: 5 * time.Second, MaxResponseBytes: 16}

// local is a client that may reach the loopback servers of these tests.
func local(t *testing.T, cfg Config) *http.Client {
	t.Helper()
	client, err := newClient(cfg, func(ip netip.Addr) bool { return ip.IsLoopback() })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.CloseIdleConnections)
	return client
}

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func get(t *testing.T, client *http.Client, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return client.Do(req)
}

func TestNewRequiresBothBounds(t *testing.T) {
	for name, cfg := range map[string]Config{
		"no timeout":       {MaxResponseBytes: 1},
		"negative timeout": {Timeout: -time.Second, MaxResponseBytes: 1},
		"no size":          {Timeout: time.Second},
		"negative size":    {Timeout: time.Second, MaxResponseBytes: -1},
	} {
		if _, err := New(cfg); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPublic(t *testing.T) {
	allowed := []string{
		"1.1.1.1", "8.8.8.8", "11.0.0.1", "100.128.0.1", "140.82.112.3", "172.32.0.1",
		"::ffff:8.8.8.8", "2606:4700:4700::1111", "2a00:1450:4007:80e::200e",
	}
	refused := []string{
		// Loopback and unspecified.
		"127.0.0.1", "127.255.255.254", "::1", "0.0.0.0", "0.1.2.3", "::",
		// Private.
		"10.0.0.1", "172.16.0.1", "172.31.255.255", "192.168.1.1", "fc00::1", "fd12:3456::1", "fec0::1",
		// Link-local, with the metadata service of clouds.
		"169.254.169.254", "fe80::1", "fe80::1%eth0",
		// Shared, reserved, documentation, multicast and broadcast.
		"100.64.0.1", "100.100.100.200", "192.0.0.192", "192.0.2.1", "192.88.99.1", "198.18.0.1",
		"198.51.100.1", "203.0.113.1", "224.0.0.1", "240.0.0.1", "255.255.255.255",
		"ff02::1", "100::1", "2001::1", "2001:db8::1", "3fff::1", "5f00::1",
		// IPv6 forms that carry an IPv4 address.
		"::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:169.254.169.254", "::127.0.0.1",
		"64:ff9b::7f00:1", "64:ff9b:1::a00:1", "2002:7f00:1::1",
	}
	for _, address := range allowed {
		if !public(netip.MustParseAddr(address)) {
			t.Errorf("%s: refused", address)
		}
	}
	for _, address := range refused {
		if public(netip.MustParseAddr(address)) {
			t.Errorf("%s: allowed", address)
		}
	}
	if public(netip.Addr{}) {
		t.Error("the zero address is allowed")
	}
}

// The client of production, against a server that listens: a refusal must come
// before the request reaches it, whatever the way the address is written.
func TestNewRefusesLocalAddresses(t *testing.T) {
	var hits atomic.Int32
	server := serve(t, func(http.ResponseWriter, *http.Request) { hits.Add(1) })
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	hosts := []string{
		"127.0.0.1",
		"localhost", // a name: only the resolved address tells
		"0.0.0.0",
		"[::1]",
		"[::ffff:127.0.0.1]",
		"10.0.0.1",
		"192.168.0.1",
		"169.254.169.254",
		"[fd00::1]",
	}
	for _, host := range hosts {
		resp, err := get(t, client, "http://"+host+":"+port+"/")
		if err == nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, ErrForbiddenAddress) {
			t.Errorf("%s: error %v, want ErrForbiddenAddress", host, err)
		}
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("the server received %d requests", n)
	}
}

func TestControlRefusesAnAddressItCannotRead(t *testing.T) {
	err := control(public)("tcp4", "not an address", nil)
	if !errors.Is(err, ErrForbiddenAddress) {
		t.Errorf("error %v, want ErrForbiddenAddress", err)
	}
}

// A proxy would dial the target itself, so the check would only see the proxy.
func TestNewIgnoresProxies(t *testing.T) {
	client, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	transport := client.Transport.(limitedTransport).next
	if transport.Proxy != nil || transport.DialTLSContext != nil || transport.DialContext == nil {
		t.Error("the transport can connect without the address check")
	}
}

func TestResponseSize(t *testing.T) {
	atLimit := strings.Repeat("a", int(config.MaxResponseBytes))
	cases := map[string]struct {
		handler http.HandlerFunc
		err     error
	}{
		"empty": {handler: func(http.ResponseWriter, *http.Request) {}},
		"at the limit": {handler: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, atLimit)
		}},
		"one byte over": {handler: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, atLimit+"a")
		}, err: ErrResponseTooLarge},
		"chunked, length unknown": {handler: func(w http.ResponseWriter, _ *http.Request) {
			for range 10 {
				_, _ = io.WriteString(w, atLimit)
				_ = http.NewResponseController(w).Flush()
			}
		}, err: ErrResponseTooLarge},
		"small on the wire, large once decompressed": {handler: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Encoding", "gzip")
			z := gzip.NewWriter(w)
			_, _ = io.WriteString(z, strings.Repeat("a", 100_000))
			_ = z.Close()
		}, err: ErrResponseTooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp, err := get(t, local(t, config), serve(t, tc.handler).URL)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			body, err := io.ReadAll(resp.Body)
			if !errors.Is(err, tc.err) {
				t.Errorf("error %v, want %v", err, tc.err)
			}
			if int64(len(body)) > config.MaxResponseBytes {
				t.Errorf("%d bytes were read", len(body))
			}
		})
	}
}

func TestResponseHeadersAreBounded(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Large", strings.Repeat("a", 2*maxHeaderBytes))
	})
	resp, err := get(t, local(t, config), server.URL)
	if err == nil {
		_ = resp.Body.Close()
		t.Error("headers over the bound were accepted")
	}
}

func TestCloseIdleConnections(t *testing.T) {
	closed := make(chan struct{}, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closed <- struct{}{}
		}
	}
	server.Start()
	t.Cleanup(server.Close)

	client := local(t, config)
	resp, err := get(t, client, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	client.CloseIdleConnections()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Error("the idle connection was kept")
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	var followed atomic.Int32
	target := serve(t, func(http.ResponseWriter, *http.Request) { followed.Add(1) })
	for _, status := range []int{
		http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect,
	} {
		server := serve(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, status)
		})
		resp, err := get(t, local(t, config), server.URL)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != status || resp.Header.Get("Location") != target.URL {
			t.Errorf("status %d and location %q, want %d handed back", resp.StatusCode, resp.Header.Get("Location"), status)
		}
	}
	if n := followed.Load(); n != 0 {
		t.Errorf("%d redirects were followed", n)
	}
}

func TestTimeout(t *testing.T) {
	cases := map[string]func(http.ResponseWriter){
		"no answer": func(http.ResponseWriter) {},
		"body that stalls": func(w http.ResponseWriter) {
			_, _ = io.WriteString(w, "a")
			_ = http.NewResponseController(w).Flush()
		},
	}
	for name, start := range cases {
		t.Run(name, func(t *testing.T) {
			release := make(chan struct{})
			server := serve(t, func(w http.ResponseWriter, _ *http.Request) {
				start(w)
				<-release
			})
			// Runs before the Close of the server, which waits for the handler.
			t.Cleanup(func() { close(release) })

			client := local(t, Config{Timeout: 200 * time.Millisecond, MaxResponseBytes: 16})
			resp, err := get(t, client, server.URL)
			if err == nil {
				defer func() { _ = resp.Body.Close() }()
				_, err = io.ReadAll(resp.Body)
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("error %v, want a deadline", err)
			}
		})
	}
}
