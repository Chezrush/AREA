package authtoken

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	metadataKey = "authorization"
	scheme      = "Bearer "
)

// open lists the services that carry no data of a user: healthchecks, and
// reflection, which is only registered in development.
var open = []string{"/grpc.health.v1.Health/", "/grpc.reflection."}

type userKey struct{}

// WithUser returns a context whose calls are made for the user userID.
func WithUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userKey{}, userID)
}

// User returns the user that the call is made for, if any. In a service it is
// set only from a verified token.
func User(ctx context.Context) (string, bool) {
	id, _ := ctx.Value(userKey{}).(string)
	return id, id != ""
}

// UnaryClientInterceptor signs a token for each call whose context has a user.
func (i *Issuer) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if id, ok := User(ctx); ok {
			ctx = metadata.AppendToOutgoingContext(ctx, metadataKey, scheme+i.Issue(id))
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// Guard refuses the calls of a gRPC server that carry no valid token.
type Guard struct {
	Verifier *Verifier
	// Domain is the ErrorInfo domain of the service ("area.engine").
	Domain string
	// Anonymous lists the full names of the methods that need no token. Every
	// other method does, so a new one is protected until it is listed here.
	Anonymous []string
	Logger    *slog.Logger
}

// ServerOptions adds the guard to a server, after its other interceptors.
func (g Guard) ServerOptions() []grpc.ServerOption {
	return []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			ctx, err := g.check(ctx, info.FullMethod)
			if err != nil {
				return nil, err
			}
			return handler(ctx, req)
		}),
		grpc.ChainStreamInterceptor(func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
			ctx, err := g.check(stream.Context(), info.FullMethod)
			if err != nil {
				return err
			}
			return handler(srv, userStream{ServerStream: stream, ctx: ctx})
		}),
	}
}

func (g Guard) check(ctx context.Context, method string) (context.Context, error) {
	isOpen := func(prefix string) bool { return strings.HasPrefix(method, prefix) }
	if slices.ContainsFunc(open, isOpen) || slices.Contains(g.Anonymous, method) {
		return ctx, nil
	}
	reason := ErrInvalid
	if values := metadata.ValueFromIncomingContext(ctx, metadataKey); len(values) == 1 {
		if token, found := strings.CutPrefix(values[0], scheme); found {
			id, err := g.Verifier.Verify(token)
			if err == nil {
				return WithUser(ctx, id), nil
			}
			reason = err
		}
	}
	g.Logger.WarnContext(ctx, "call refused", slog.String("method", method), slog.Any("error", reason))
	return nil, apperr.ToGRPC(g.Domain, apperr.New(apperr.AuthUnauthenticated, "The call carries no valid gateway token."))
}

type userStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // the context that Context() exposes
}

func (s userStream) Context() context.Context { return s.ctx }
