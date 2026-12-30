// Package microsoft is the Microsoft provider: it watches the Outlook inbox and
// calendar of a user, and sends emails, creates events and
// saves files in OneDrive (docs/en/providers/microsoft.md).
package microsoft

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

// Manifest declares the provider.
//
//go:embed manifest.yaml
var Manifest []byte

const (
	graphHost = "graph.microsoft.com"
	graphURL  = "https://" + graphHost + "/v1.0"
	// defaultWait is used when Microsoft limits the requests without saying for
	// how long; maxWait bounds an announced delay.
	defaultWait = 30 * time.Second
	maxWait     = 24 * time.Hour
)

// refusalError is the cause of a failure when Microsoft Graph refuses a request.
type refusalError struct {
	status catalog.StatusError
	// codes are the error codes of the answer, the most detailed last.
	codes []string
}

func (e refusalError) Error() string { return "microsoft: " + e.status.Error() }

func (e refusalError) Unwrap() error { return e.status }

// Account names the Microsoft account that an access token belongs to.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	var user struct {
		ID            string `json:"id"`
		Mail          string `json:"mail"`
		PrincipalName string `json:"userPrincipalName"`
	}
	call := catalog.Call{Client: client, AccessToken: accessToken}
	if err := get(ctx, call, graphURL+"/me?$select=id,mail,userPrincipalName", "", &user); err != nil {
		return catalog.Account{}, fmt.Errorf("microsoft: read the account: %w", err)
	}
	if user.ID == "" {
		return catalog.Account{}, fmt.Errorf("microsoft: read the account: %w", catalog.ErrUnreadable)
	}
	return catalog.Account{ID: user.ID, Label: cmp.Or(user.Mail, user.PrincipalName, user.ID)}, nil
}

// get reads address into into. prefer is the Prefer header, if any.
func get(ctx context.Context, call catalog.Call, address, prefer string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return fmt.Errorf("microsoft: build the request: %w", err)
	}
	if prefer != "" {
		req.Header.Set("Prefer", prefer)
	}
	_, err = do(call, req, into)
	return err
}

// send writes payload to address and returns the results of do.
func send(ctx context.Context, call catalog.Call, method, address, contentType string, payload []byte, into any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("microsoft: build the request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	return do(call, req, into)
}

// do sends a request with the token of the user and reads a 2xx answer into
// into, unless it is nil. The status is 0 without an answer; any status but 2xx is an error of the
// connector contract.
func do(call catalog.Call, req *http.Request, into any) (int, error) {
	req.Header.Set("Authorization", "Bearer "+call.AccessToken)
	resp, err := call.Client.Do(req)
	if err != nil {
		return 0, apperr.Wrap(apperr.ProviderUnavailable, err, "Microsoft cannot be reached for now.")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, failure(resp)
	}
	if into == nil {
		return resp.StatusCode, nil
	}
	err = json.NewDecoder(resp.Body).Decode(into)
	switch {
	case errors.Is(err, egress.ErrResponseTooLarge):
		// The same answer would be too large again: retrying cannot succeed.
		return resp.StatusCode, apperr.Wrap(apperr.ProviderRejected, err, "The answer of Microsoft is too large to be read.")
	case err != nil:
		return resp.StatusCode, unreadable(err)
	}
	return resp.StatusCode, nil
}

func unreadable(err error) error {
	return apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of Microsoft is unreadable.")
}

// graphError is the error of an answer. It can hold a more detailed one.
type graphError struct {
	Code  string      `json:"code"`
	Inner *graphError `json:"innerError"`
}

func failure(resp *http.Response) error {
	var answer struct {
		Error *graphError `json:"error"`
	}
	// The status is enough without a readable body.
	_ = json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&answer)
	cause := refusalError{status: catalog.StatusError(resp.StatusCode)}
	for detail := answer.Error; detail != nil; detail = detail.Inner {
		cause.codes = append(cause.codes, detail.Code)
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return catalog.ErrTokenRejected
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusServiceUnavailable && resp.Header.Get("Retry-After") != "":
		return catalog.RateLimitedError{RetryAfter: retryAfter(resp.Header)}
	case resp.StatusCode == http.StatusForbidden:
		return apperr.Wrap(apperr.ProviderRejected, cause,
			"Microsoft refuses the request: this account or its organization does not allow it.")
	case resp.StatusCode >= http.StatusInternalServerError:
		return apperr.Wrap(apperr.ProviderUnavailable, cause, "Microsoft fails for now.")
	default:
		return apperr.Wrap(apperr.ProviderRejected, cause, "Microsoft refuses the request.")
	}
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.ParseInt(header.Get("Retry-After"), 10, 64)
	if err != nil || seconds <= 0 {
		return defaultWait
	}
	return time.Duration(min(seconds, int64(maxWait/time.Second))) * time.Second
}

// onGraph accepts only a link to Microsoft Graph itself: the token of the user
// goes with the request, and must not leave for another host.
func onGraph(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Scheme == "https" && u.Host == graphHost && u.User == nil && strings.HasPrefix(u.Path, "/v1.0/")
}

// singleLine makes a text written by a stranger safe to reuse in a title: it
// replaces the control characters, the line and paragraph separators and the
// characters that reorder text.
func singleLine(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
			r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069' {
			return ' '
		}
		return r
	}, text)
}
