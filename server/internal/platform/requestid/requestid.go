// Package requestid attribue un identifiant à chaque requête et le propage de la gateway aux
// services internes, pour retrouver une requête dans les journaux de tous les services.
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
	// Header est l'en-tête HTTP qui porte l'identifiant, en requête comme en réponse.
	Header = "X-Request-ID"
	// metadataKey est la clé des métadonnées gRPC qui porte l'identifiant entre services.
	metadataKey = "x-request-id"
	maxLength   = 128
)

type ctxKey struct{}

// FromContext renvoie l'identifiant de la requête en cours, ou "" s'il n'y en a pas.
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// WithID renvoie un contexte qui porte l'identifiant id.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// New génère un identifiant aléatoire de 128 bits, en hexadécimal.
func New() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read ne renvoie jamais d'erreur (Go ≥ 1.24)
	return hex.EncodeToString(b[:])
}

// valid accepte un identifiant fourni par l'appelant seulement s'il est court et composé de
// caractères sans danger pour les journaux et les en-têtes (pas d'injection de ligne).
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

// Middleware reprend l'en-tête X-Request-ID s'il est valide, en génère un sinon, le place dans
// le contexte et le renvoie dans la réponse.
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

// UnaryClientInterceptor ajoute l'identifiant du contexte aux métadonnées des appels gRPC sortants.
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if id := FromContext(ctx); id != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, metadataKey, id)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// UnaryServerInterceptor reprend l'identifiant des métadonnées entrantes, ou en génère un.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(WithID(ctx, fromIncoming(ctx)), req)
	}
}

// StreamServerInterceptor fait de même pour les appels gRPC en flux.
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
	ctx context.Context //nolint:containedctx // contexte enrichi exposé par Context()
}

func (s *wrappedStream) Context() context.Context { return s.ctx }
