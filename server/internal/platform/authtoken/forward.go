package authtoken

import (
	"context"

	"google.golang.org/grpc/metadata"
)

// Forward returns a context whose calls carry the gateway token of the call that
// ctx serves, so that a service can ask another one about the same user. It signs
// nothing: the token keeps its user and its short life. Without a token, ctx is
// returned as it is, and the other service refuses the call.
func Forward(ctx context.Context) context.Context {
	if values := metadata.ValueFromIncomingContext(ctx, metadataKey); len(values) == 1 {
		return metadata.AppendToOutgoingContext(ctx, metadataKey, values[0])
	}
	return ctx
}
