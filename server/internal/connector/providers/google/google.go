// Package google is the Google provider: it watches the Gmail inbox, the
// calendar and a Drive folder of a user, creates events in the calendar,
// sends emails and adds rows to a spreadsheet (docs/en/providers/google.md).
package google

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

// Manifest declares the provider.
//
//go:embed manifest.yaml
var Manifest []byte

const (
	gmailURL    = "https://gmail.googleapis.com/gmail/v1/users/me"
	calendarURL = "https://www.googleapis.com/calendar/v3/calendars/primary/events"
	// defaultWait is used when Google limits the requests without saying for
	// how long; maxWait bounds an announced delay.
	defaultWait = 30 * time.Second
	maxWait     = 24 * time.Hour
)

// limitReason finds, in a refusal, the reasons that Google gives for a limit
// that passes with time.
var limitReason = regexp.MustCompile(`(?i)"(quotaExceeded|(user)?rateLimitExceeded|dailyLimitExceeded|RATE_LIMIT_EXCEEDED|RESOURCE_EXHAUSTED)"`)

// Account names the Google account that an access token belongs to, by its
// Gmail address: no other scope is needed to read it.
func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error) {
	p, err := readProfile(ctx, catalog.Call{Client: client, AccessToken: accessToken})
	if err != nil {
		return catalog.Account{}, fmt.Errorf("google: read the account: %w", err)
	}
	if p.EmailAddress == "" {
		return catalog.Account{}, fmt.Errorf("google: read the account: %w", catalog.ErrUnreadable)
	}
	return catalog.Account{ID: p.EmailAddress, Label: p.EmailAddress}, nil
}

// send calls an API with the token of the user and reads a 2xx answer into
// into. The status is 0 without an answer; any status but 2xx is an error of
// the connector contract.
func send(ctx context.Context, call catalog.Call, method, address string, body []byte, into any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("google: build the request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+call.AccessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := call.Client.Do(req)
	if err != nil {
		return 0, apperr.Wrap(apperr.ProviderUnavailable, err, "Google cannot be reached for now.")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, failure(resp)
	}
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		return resp.StatusCode, unreadable(err)
	}
	return resp.StatusCode, nil
}

// unreadable is the error of an accepted request whose answer cannot be used.
func unreadable(err error) error {
	if errors.Is(err, egress.ErrResponseTooLarge) {
		// The same answer would be too large again: retrying cannot succeed.
		return apperr.Wrap(apperr.ProviderRejected, err, "The answer of Google is too large to be read.")
	}
	return apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of Google is unreadable.")
}

func failure(resp *http.Response) error {
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	why := reason(answer)
	cause := fmt.Errorf("google: %w", catalog.Refused(resp.StatusCode, why, reasons...))
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return catalog.ErrTokenRejected
	// Google also limits with 403, told apart by the reason.
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && limitReason.Match(answer):
		return catalog.RateLimitedError{RetryAfter: retryAfter(resp.Header), Status: resp.StatusCode}
	case why == "insufficientPermissions", why == "ACCESS_TOKEN_SCOPE_INSUFFICIENT":
		return apperr.Wrap(apperr.ProviderRejected, cause,
			"Google refuses the request: connect the service again and grant every permission.")
	case why == "accessNotConfigured", why == "SERVICE_DISABLED":
		return apperr.Wrap(apperr.ProviderRejected, cause,
			"The API of Google that this needs is not enabled for the product: only its administrator can enable it.")
	case resp.StatusCode == http.StatusForbidden:
		return apperr.Wrap(apperr.ProviderRejected, cause,
			"Google refuses the request: this account may not do it, or did not grant the permission.")
	case resp.StatusCode == http.StatusNotFound:
		return apperr.Wrap(apperr.ProviderRejected, cause,
			"Google does not find what the request names: it is missing, or this account cannot see it.")
	case resp.StatusCode >= http.StatusInternalServerError:
		return apperr.Wrap(apperr.ProviderUnavailable, cause, "Google fails for now.")
	default:
		return apperr.Wrap(apperr.ProviderRejected, cause, "Google refuses the request.")
	}
}

// reasons are the codes of the Google APIs that help to understand a refusal.
var reasons = []string{
	"accessNotConfigured", "badRequest", "domainPolicy", "failedPrecondition", "forbidden",
	"insufficientPermissions", "invalid", "invalidArgument", "notFound", "required",
	"ACCESS_TOKEN_SCOPE_INSUFFICIENT", "FAILED_PRECONDITION", "INVALID_ARGUMENT", "NOT_FOUND", "PERMISSION_DENIED", "SERVICE_DISABLED",
}

// reason reads the code of an error answer, the most precise first; empty when
// it has none. The older APIs of Google list errors, the others give details.
func reason(answer []byte) string {
	var body struct {
		Error struct {
			Status string       `json:"status"`
			Errors []withReason `json:"errors"`
			// Some details have no reason.
			Details []withReason `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(answer, &body); err != nil {
		return ""
	}
	for _, detail := range slices.Concat(body.Error.Errors, body.Error.Details) {
		if detail.Reason != "" {
			return detail.Reason
		}
	}
	return body.Error.Status
}

type withReason struct {
	Reason string `json:"reason"`
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.ParseInt(header.Get("Retry-After"), 10, 64)
	if err != nil || seconds <= 0 {
		return defaultWait
	}
	return time.Duration(min(seconds, int64(maxWait/time.Second))) * time.Second
}
