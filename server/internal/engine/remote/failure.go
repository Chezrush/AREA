package remote

import (
	"errors"
	"regexp"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

// Failure is what a provider answered to a failed call. It holds no text of the
// provider, so that it can be stored and shown.
type Failure struct {
	Status     int           // HTTP status; 0 when it did not answer
	Reason     string        // code of a closed list of connector; empty when unknown
	RetryAfter time.Duration // the wait it asked for; 0 for none
}

// A sentence, an address or a token cannot pass for a reason.
var reasonPattern = regexp.MustCompile(`^[A-Za-z]+(_[A-Za-z]+)*$`)

const maxReason = 40

// FailureOf reads the Failure that connector joined to err; zero without one.
func FailureOf(err error) Failure {
	var carrier interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &carrier) {
		return Failure{}
	}
	var f Failure
	for _, d := range carrier.GRPCStatus().Details() {
		switch d := d.(type) {
		case *connectorv1.ProviderFailure:
			if s := int(d.GetHttpStatus()); s >= 100 && s <= 599 {
				f.Status = s
			}
			if r := d.GetReason(); len(r) <= maxReason && reasonPattern.MatchString(r) {
				f.Reason = r
			}
		case *errdetails.RetryInfo:
			f.RetryAfter = max(d.GetRetryDelay().AsDuration(), 0)
		}
	}
	return f
}
