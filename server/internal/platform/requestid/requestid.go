// Package requestid gives every request an identifier and carries it from the gateway to the
// internal services, so that one request can be found in the logs of all of them.
package requestid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	// Header is the HTTP header that carries the identifier, in requests and in responses.
	Header = "X-Request-ID"
	// metadataKey is the gRPC metadata key that carries the identifier between services.
	metadataKey = "x-request-id"
	maxLength   = 128
)

type ctxKey struct{}

// FromContext returns the identifier of the current request, or "" when there is none.
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// WithID returns a context that carries id.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// New returns a random 128-bit identifier, in hexadecimal.
func New() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error (Go ≥ 1.24)
	return hex.EncodeToString(b[:])
}

// valid accepts an identifier given by the caller only when it is short and made of characters that
// are safe in logs and headers (no line injection).
func valid(id string) bool {
	if id == "" || len(id) > maxLength {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
		default:
			return false
		}
	}
	return true
}

// Middleware keeps the X-Request-ID header when it is valid, generates one otherwise, puts it in the
// context and returns it in the response.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(Header)
		if !valid(id) {
			id = New()
		}
		w.Header().Set(Header, id)
		next.ServeHTTP(w, r.WithContext(WithID(r.Context(), id)))
	})
}

// UnaryClientInterceptor adds the identifier of the context to the metadata of outgoing gRPC calls.
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if id := FromContext(ctx); id != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, metadataKey, id)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// UnaryServerInterceptor takes the identifier from the incoming metadata, or generates one.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(WithID(ctx, fromIncoming(ctx)), req)
	}
}

// StreamServerInterceptor does the same for streaming gRPC calls.
func StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, &wrappedStream{ServerStream: ss, ctx: WithID(ss.Context(), fromIncoming(ss.Context()))})
	}
}

func fromIncoming(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if v := md.Get(metadataKey); len(v) > 0 && valid(v[0]) {
			return v[0]
		}
	}
	return New()
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // enriched context, exposed by Context()
}

func (s *wrappedStream) Context() context.Context { return s.ctx }
