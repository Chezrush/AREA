package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Connector is the part of the connector service that the gateway calls.
type Connector interface {
	GetCatalog(ctx context.Context, in *connectorv1.GetCatalogRequest, opts ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error)
	ListConnections(ctx context.Context, in *connectorv1.ListConnectionsRequest, opts ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error)
	GetConnection(ctx context.Context, in *connectorv1.GetConnectionRequest, opts ...grpc.CallOption) (*connectorv1.GetConnectionResponse, error)
	ReturnToApp(ctx context.Context, in *connectorv1.ReturnToAppRequest, opts ...grpc.CallOption) (*connectorv1.ReturnToAppResponse, error)
	FinishConnection(ctx context.Context, in *connectorv1.FinishConnectionRequest, opts ...grpc.CallOption) (*connectorv1.FinishConnectionResponse, error)
	DeleteConnection(ctx context.Context, in *connectorv1.DeleteConnectionRequest, opts ...grpc.CallOption) (*connectorv1.DeleteConnectionResponse, error)
	ListOptions(ctx context.Context, in *connectorv1.ListOptionsRequest, opts ...grpc.CallOption) (*connectorv1.ListOptionsResponse, error)
	StartConnection(ctx context.Context, in *connectorv1.StartConnectionRequest, opts ...grpc.CallOption) (*connectorv1.StartConnectionResponse, error)
	CompleteConnection(ctx context.Context, in *connectorv1.CompleteConnectionRequest, opts ...grpc.CallOption) (*connectorv1.CompleteConnectionResponse, error)
}

// revalidated lets a client keep the catalogue, on condition that it asks with
// its ETag before using it again. Every other response is never stored.
type revalidated struct{ GetAboutResponseObject }

// VisitGetAboutResponse implements GetAboutResponseObject.
func (r revalidated) VisitGetAboutResponse(w http.ResponseWriter) error {
	w.Header().Set("Cache-Control", "no-cache")
	return r.GetAboutResponseObject.VisitGetAboutResponse(w)
}

// GetAbout implements GET /about.json.
func (s *Server) GetAbout(ctx context.Context, request GetAboutRequestObject) (GetAboutResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	catalog, err := s.connector.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	etag := `"` + catalog.GetCatalogVersion() + `"`
	if known := request.Params.IfNoneMatch; known != nil && matches(*known, etag) {
		return revalidated{GetAbout304Response{Headers: GetAbout304ResponseHeaders{ETag: etag, XRequestID: &id}}}, nil
	}
	body, err := aboutBody(catalog)
	if err != nil {
		return nil, err
	}
	return revalidated{GetAbout200JSONResponse{Body: body, Headers: GetAbout200ResponseHeaders{ETag: etag, XRequestID: &id}}}, nil
}

// matches compares an If-None-Match header with etag as RFC 9110 asks: it may
// list several tags, and a weak one matches too.
func matches(ifNoneMatch, etag string) bool {
	for tag := range strings.SplitSeq(ifNoneMatch, ",") {
		tag = strings.TrimPrefix(strings.TrimSpace(tag), "W/")
		if tag == etag || tag == "*" {
			return true
		}
	}
	return false
}

func aboutBody(catalog *connectorv1.GetCatalogResponse) (About, error) {
	body := About{
		SchemaVersion:  int(catalog.GetSchemaVersion()),
		CatalogVersion: catalog.GetCatalogVersion(),
		Services:       []Service{},
	}
	for _, provider := range catalog.GetProviders() {
		service := Service{
			Id:          provider.GetId(),
			Name:        localizedText(provider.GetName()),
			Description: optionalText(provider.GetDescription()),
			Actions:     []Component{},
			Reactions:   []Component{},
			Category:    optional(provider.GetCategory()),
			Display:     displayBody(provider.GetDisplay()),
			Permissions: permissionsBody(provider.GetPermissions()),
		}
		switch provider.GetAuthType() {
		case connectorv1.AuthType_AUTH_TYPE_OAUTH2:
			service.Auth.Type = ServiceAuthTypeOauth2
		case connectorv1.AuthType_AUTH_TYPE_NONE:
			service.Auth.Type = ServiceAuthTypeNone
		default:
			return About{}, fmt.Errorf("connector sent provider %q without an authentication type", provider.GetId())
		}
		for _, action := range provider.GetActions() {
			c, err := component(action)
			if err != nil {
				return About{}, fmt.Errorf("provider %q: %w", provider.GetId(), err)
			}
			service.Actions = append(service.Actions, c)
		}
		for _, reaction := range provider.GetReactions() {
			c, err := component(reaction)
			if err != nil {
				return About{}, fmt.Errorf("provider %q: %w", provider.GetId(), err)
			}
			service.Reactions = append(service.Reactions, c)
		}
		body.Services = append(body.Services, service)
	}
	return body, nil
}

// displayBody leaves out a color that this version of the contract does not
// have: a drawing detail must not take the catalogue down.
func displayBody(d *connectorv1.Display) *ServiceDisplay {
	color := ServiceDisplayColor(d.GetColor())
	if !color.Valid() {
		return nil
	}
	return &ServiceDisplay{Mark: d.GetMark(), Color: color}
}

// permissionsBody is nil without permission: the field is then left out.
func permissionsBody(permissions []*connectorv1.Permission) *[]Permission {
	if len(permissions) == 0 {
		return nil
	}
	body := make([]Permission, len(permissions))
	for i, p := range permissions {
		body[i] = Permission{Scope: p.GetScope(), Description: localizedText(p.GetDescription())}
	}
	return &body
}

// optional is nil for an empty text, which the contract leaves out.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// declaration is what an action and a reaction of the catalogue have in common.
type declaration interface {
	GetId() string
	GetDescription() *connectorv1.LocalizedText
	GetOutputs() map[string]connectorv1.OutputType
	GetParamsSchema() *structpb.Struct
}

func component(d declaration) (Component, error) {
	c := Component{
		Id:          d.GetId(),
		Description: localizedText(d.GetDescription()),
		Outputs:     map[string]ComponentOutputs{},
	}
	for key, kind := range d.GetOutputs() {
		// OUTPUT_TYPE_STRING is "string" in the contract, and so on.
		name := ComponentOutputs(strings.ToLower(strings.TrimPrefix(kind.String(), "OUTPUT_TYPE_")))
		if !name.Valid() {
			return Component{}, fmt.Errorf("component %q publishes %q with the unknown type %v", d.GetId(), key, kind)
		}
		c.Outputs[key] = name
	}
	encoded, err := d.GetParamsSchema().MarshalJSON()
	if err == nil {
		err = json.Unmarshal(encoded, &c.Params)
	}
	if err != nil {
		return Component{}, fmt.Errorf("component %q: params schema: %w", d.GetId(), err)
	}
	return c, nil
}

// translated is a text of any service of the catalogue or of the workflows.
type translated interface {
	GetEn() string
	GetFr() string
}

func localizedText(t translated) LocalizedText {
	return LocalizedText{En: t.GetEn(), Fr: t.GetFr()}
}

func optionalText(t *connectorv1.LocalizedText) *LocalizedText {
	if t == nil {
		return nil
	}
	out := localizedText(t)
	return &out
}
