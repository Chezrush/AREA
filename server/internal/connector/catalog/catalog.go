// Package catalog builds the catalogue of services, actions and reactions from
// the manifests of the providers.
package catalog

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// schemaVersion changes when the shape of the catalogue changes incompatibly.
const schemaVersion = 1

var outputTypes = map[string]connectorv1.OutputType{
	"string":   connectorv1.OutputType_OUTPUT_TYPE_STRING,
	"number":   connectorv1.OutputType_OUTPUT_TYPE_NUMBER,
	"boolean":  connectorv1.OutputType_OUTPUT_TYPE_BOOLEAN,
	"datetime": connectorv1.OutputType_OUTPUT_TYPE_DATETIME,
	"array":    connectorv1.OutputType_OUTPUT_TYPE_ARRAY,
	"object":   connectorv1.OutputType_OUTPUT_TYPE_OBJECT,
}

var detections = map[string]connectorv1.Detection{
	"poll": connectorv1.Detection_DETECTION_POLL,
	"push": connectorv1.Detection_DETECTION_PUSH,
	"both": connectorv1.Detection_DETECTION_BOTH,
}

// Module is what a provider registers in providers.All.
type Module struct {
	// Manifest is the manifest.yaml of the provider.
	Manifest []byte
	// Account tells which third-party account an access token belongs to. It
	// calls the provider with client, which adds no credential by itself. Nil:
	// the connection names no account.
	Account func(ctx context.Context, client *http.Client, accessToken string) (Account, error)
	// Secret reads from the answer of the token endpoint a secret that the
	// handlers need, such as a webhook URL; extra returns one of its fields.
	// connector stores it encrypted. Nil: nothing is kept.
	Secret func(extra func(string) any) (string, error)
	// Revoke withdraws an access at the provider when the user disconnects it.
	// Nil: the provider has no way to, and its tokens are only deleted.
	Revoke Revoke
	// Actions holds the handler of each action of the manifest, by action id.
	Actions map[string]Poll
	// Reactions holds the handler of each reaction, by reaction id.
	Reactions map[string]Execute
	// Options holds the handler of each option source of the manifest, by its
	// full name ("github.repositories"). Nil: the provider has none.
	Options map[string]ListOptions
}

// Account is a user account at a provider.
type Account struct {
	// ID is stable: a renamed account keeps it.
	ID string
	// Label is the name shown to the user.
	Label string
}

// OAuth is what the manifest of a provider declares for its authorization code
// flow, with the handler of its module.
type OAuth struct {
	AuthorizeURL    string
	TokenURL        string
	PKCE            bool
	Scopes          []string
	AuthorizeParams map[string]string
	// CredentialsInBody sends the client credentials to the token endpoint in the
	// body of the request, not in its header.
	CredentialsInBody bool
	// ClientIDEnv and ClientSecretEnv name the variables that hold the client
	// registration of the product at the provider.
	ClientIDEnv     string
	ClientSecretEnv string
	Account         func(ctx context.Context, client *http.Client, accessToken string) (Account, error)
	Secret          func(extra func(string) any) (string, error)
	Revoke          Revoke
}

// OAuthProviders returns the OAuth declaration of every module whose provider
// uses OAuth 2.0, by provider id.
func OAuthProviders(modules []Module) (map[string]OAuth, error) {
	declared := map[string]OAuth{}
	for i, module := range modules {
		m, err := parse(module.Manifest)
		if err != nil {
			return nil, fmt.Errorf("provider %d %q: %w", i, m.ID, err)
		}
		if m.Auth.Type != "oauth2" {
			continue
		}
		declared[m.ID] = OAuth{
			AuthorizeURL:      m.Auth.AuthorizeURL,
			TokenURL:          m.Auth.TokenURL,
			PKCE:              m.Auth.PKCE,
			Scopes:            m.Auth.Scopes,
			AuthorizeParams:   m.Auth.AuthorizeParams,
			CredentialsInBody: m.Auth.ClientAuth == "body",
			ClientIDEnv:       m.Auth.ClientIDEnv,
			ClientSecretEnv:   m.Auth.ClientSecretEnv,
			Account:           module.Account,
			Secret:            module.Secret,
			Revoke:            module.Revoke,
		}
	}
	return declared, nil
}

// Build reads and validates the manifest of every module. The providers are
// ordered by id, and catalog_version is a digest of what they declare.
func Build(modules []Module) (*connectorv1.GetCatalogResponse, error) {
	var providers []*connectorv1.Provider
	for i, module := range modules {
		m, err := parse(module.Manifest)
		if err != nil {
			return nil, fmt.Errorf("provider %d %q: %w", i, m.ID, err)
		}
		provider, err := m.proto()
		if err != nil {
			return nil, fmt.Errorf("provider %q: %w", m.ID, err)
		}
		providers = append(providers, provider)
	}
	slices.SortFunc(providers, func(a, b *connectorv1.Provider) int { return cmp.Compare(a.GetId(), b.GetId()) })
	for i := 1; i < len(providers); i++ {
		if id := providers[i].GetId(); id == providers[i-1].GetId() {
			return nil, fmt.Errorf("provider %q is registered twice", id)
		}
	}
	response := &connectorv1.GetCatalogResponse{SchemaVersion: schemaVersion, Providers: providers}
	content, err := proto.MarshalOptions{Deterministic: true}.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("serialize the catalogue: %w", err)
	}
	response.CatalogVersion = hex.EncodeToString(crypto.Digest(content))
	return response, nil
}

func (m manifest) proto() (*connectorv1.Provider, error) {
	p := &connectorv1.Provider{
		Id:       m.ID,
		Name:     m.Name.proto(),
		AuthType: connectorv1.AuthType_AUTH_TYPE_NONE,
		Category: m.Category,
		Display:  &connectorv1.Display{Mark: m.Display.Mark, Color: m.Display.Color},

		Permissions: m.permissionsProto(),
	}
	if m.Description != nil {
		p.Description = m.Description.proto()
	}
	if m.Auth.Type == "oauth2" {
		p.AuthType = connectorv1.AuthType_AUTH_TYPE_OAUTH2
	}
	for _, a := range m.Actions {
		schema, err := a.Params.proto()
		if err != nil {
			return nil, fmt.Errorf("action %q: %w", a.ID, err)
		}
		action := &connectorv1.Action{
			Id:           a.ID,
			Description:  a.Description.proto(),
			ParamsSchema: schema,
			Outputs:      outputsProto(a.Outputs),
			Detection:    detections[a.Detection],
		}
		if a.Interval != nil {
			action.DefaultPollInterval = durationpb.New(a.Interval.Default)
			action.MinPollInterval = durationpb.New(a.Interval.Min)
		}
		p.Actions = append(p.Actions, action)
	}
	for _, r := range m.Reactions {
		schema, err := r.Params.proto()
		if err != nil {
			return nil, fmt.Errorf("reaction %q: %w", r.ID, err)
		}
		effect := connectorv1.Effect_EFFECT_READ_ONLY
		switch {
		case *r.SideEffect && r.Idempotency == "native":
			effect = connectorv1.Effect_EFFECT_IDEMPOTENT
		case *r.SideEffect:
			effect = connectorv1.Effect_EFFECT_NOT_IDEMPOTENT
		}
		p.Reactions = append(p.Reactions, &connectorv1.Reaction{
			Id:           r.ID,
			Description:  r.Description.proto(),
			ParamsSchema: schema,
			Outputs:      outputsProto(r.Outputs),
			Effect:       effect,
		})
	}
	return p, nil
}

func (t text) proto() *connectorv1.LocalizedText {
	return &connectorv1.LocalizedText{En: t.En, Fr: t.Fr}
}

func (p params) proto() (*structpb.Struct, error) {
	// The contract requires properties, even without any parameter.
	if p.Properties == nil {
		p.Properties = map[string]param{} //nolint:revive // modifies-value-receiver: only the copy that is encoded takes the default
	}
	encoded, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("encode the params schema: %w", err)
	}
	schema := &structpb.Struct{}
	if err := schema.UnmarshalJSON(encoded); err != nil {
		return nil, fmt.Errorf("encode the params schema: %w", err)
	}
	return schema, nil
}

func outputsProto(outputs map[string]string) map[string]connectorv1.OutputType {
	out := make(map[string]connectorv1.OutputType, len(outputs))
	for key, kind := range outputs {
		out[key] = outputTypes[kind]
	}
	return out
}
