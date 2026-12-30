package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"

	"golang.org/x/oauth2"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

// describe says why a call to a provider failed: the status of its answer, or
// the kind of failure. The text of the error is left out, as it may quote the
// URL, what was sent or what the provider answered.
func describe(err error) slog.Attr {
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) && refused.Response != nil {
		return slog.Group("answer", slog.Int("status", refused.Response.StatusCode), slog.String("code", refused.ErrorCode))
	}
	if status, ok := errors.AsType[catalog.StatusError](err); ok {
		return slog.Group("answer", slog.Int("status", int(status)))
	}
	return slog.String("cause", kind(err))
}

func kind(err error) string {
	var (
		network     net.Error
		dns         *net.DNSError
		operation   *net.OpError
		certificate *tls.CertificateVerificationError
		syntax      *json.SyntaxError
		mismatch    *json.UnmarshalTypeError
	)
	switch {
	case errors.Is(err, egress.ErrForbiddenAddress):
		return "forbidden address"
	case errors.Is(err, egress.ErrResponseTooLarge):
		return "answer too large"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		return "timeout"
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &certificate):
		return "certificate"
	case errors.As(err, &operation):
		return "network"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "answer cut short"
	case errors.Is(err, catalog.ErrUnreadable), errors.As(err, &syntax), errors.As(err, &mismatch):
		return "unreadable answer"
	default:
		return "other"
	}
}

// ProviderFailure tells what the provider answered in err, for the user who reads
// the run: the HTTP status, 0 without an answer, and a reason from a closed list.
// Like describe, it never repeats the text of an error.
func ProviderFailure(err error) (status int, reason string) {
	if refused, ok := errors.AsType[*oauth2.RetrieveError](err); ok && refused.Response != nil {
		return refused.Response.StatusCode, ""
	}
	if limited, ok := rateLimit(err); ok {
		return limited.Status, ""
	}
	if answered, ok := errors.AsType[catalog.StatusError](err); ok {
		why, _ := errors.AsType[catalog.ReasonError](err)
		return int(answered), string(why)
	}
	if why := kind(err); why != "other" {
		return 0, strings.ReplaceAll(why, " ", "_")
	}
	return 0, ""
}
