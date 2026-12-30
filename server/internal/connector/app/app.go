// Package app holds the use cases of connector: connecting third-party accounts
// and keeping their tokens usable.
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"golang.org/x/oauth2"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// ErrNotFound is returned by a Store when there is no such row.
var ErrNotFound = errors.New("not found")

// Status tells whether a connection can still be used.
type Status string

// The statuses of a connection, as the database keeps them.
const (
	StatusConnected   Status = "connected"
	StatusNeedsReauth Status = "needs_reauth"
)

// Reason tells why a connection has to be authorized again.
type Reason string

// The reasons of StatusNeedsReauth, as the database keeps them.
const (
	// ReasonRevoked: the provider refuses the access it gave.
	ReasonRevoked Reason = "revoked"
	// ReasonExpired: the access has run out and the provider gave no way to renew it.
	ReasonExpired Reason = "expired"
)

// Connection is a third-party account that a user has connected.
type Connection struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	ProviderID string
	Status     Status
	// StatusReason is empty unless Status is StatusNeedsReauth.
	StatusReason Reason
	// StatusChangedAt is since when Status holds.
	StatusChangedAt time.Time
	AccountID       string
	AccountLabel    string
	// Scopes are those that the provider granted.
	Scopes    []string
	CreatedAt time.Time
}

// Tokens are the tokens of a connection as they are stored: sealed.
type Tokens struct {
	KeyID  string
	Access []byte
	// Refresh is nil when the provider gave none.
	Refresh []byte
	// Secret is what catalog.Module.Secret kept; nil without it. A refresh
	// leaves it unchanged.
	Secret []byte
	// ExpiresAt is zero for a token that does not expire.
	ExpiresAt time.Time
}

// Stored is what the database holds of one connection to use it.
type Stored struct {
	ConnectionID uuid.UUID
	Status       Status
	// AccountID is empty when the provider names no account.
	AccountID string
	Tokens    Tokens
}

// Update is what a refresh changes. The zero value changes nothing.
type Update struct {
	// Tokens replaces the stored ones; a nil Refresh keeps the current one.
	Tokens *Tokens
	// NeedsReauth says why the connection is lost; empty: it is not.
	NeedsReauth Reason
}

// State is an authorization that was started and not finished.
type State struct {
	ID         uuid.UUID
	Hash       []byte
	UserID     uuid.UUID
	ProviderID string
	// CodeVerifier is empty for a provider without PKCE.
	KeyID        string
	CodeVerifier []byte
	ExpiresAt    time.Time
	// ReturnURL is the link of the app that started the flow, empty for the web
	// client. Code is set once the provider answered: Hash is then the ticket's.
	ReturnURL string
	Code      []byte
}

// Store keeps connections and pending authorizations.
type Store interface {
	CreateState(ctx context.Context, state State) error
	// ConsumeState removes and returns the live state of userID that has this
	// hash, or ErrNotFound.
	ConsumeState(ctx context.Context, hash []byte, userID uuid.UUID, now time.Time) (State, error)
	// TakeAppState removes and returns the live state of the app that has this
	// hash and no code yet, whoever it belongs to, or ErrNotFound.
	TakeAppState(ctx context.Context, hash []byte, now time.Time) (State, error)
	// ConsumeTicket removes and returns the live state of userID whose ticket has
	// this hash, or ErrNotFound.
	ConsumeTicket(ctx context.Context, hash []byte, userID uuid.UUID, now time.Time) (State, error)
	DeleteExpiredStates(ctx context.Context, now time.Time) error
	// SaveConnection stores a new authorization. When the user already has a
	// connection to the provider, it is kept and takes the new tokens. seal is
	// given the id that the connection has, to bind the tokens to it.
	SaveConnection(ctx context.Context, connection Connection, now time.Time, seal func(uuid.UUID) Tokens) error
	// Tokens returns ErrNotFound when the user has not connected the provider.
	Tokens(ctx context.Context, userID uuid.UUID, providerID string) (Stored, error)
	// Refresh holds the connection while update runs, so that no other call
	// refreshes it, and stores what update returns. An error changes nothing.
	// ctx bounds the wait for the connection, not update.
	Refresh(ctx context.Context, userID uuid.UUID, providerID string, now time.Time, update func(Stored) (Update, error)) error
	// Connections returns up to limit connections of the user that come after
	// the connection after, oldest first. A providerID that is not empty keeps
	// only its connection.
	Connections(ctx context.Context, userID uuid.UUID, providerID string, after uuid.UUID, limit int) ([]Connection, error)
	// Connection returns ErrNotFound for the connection of another user.
	Connection(ctx context.Context, userID, id uuid.UUID) (Connection, error)
	// Statuses leaves out a provider that the user has not connected.
	Statuses(ctx context.Context, userID uuid.UUID, providerIDs []string) (map[string]Status, error)
	// DeleteConnection removes a connection of the user with its tokens, and
	// returns its provider and what it held. ErrNotFound: there was none.
	DeleteConnection(ctx context.Context, userID, id uuid.UUID) (string, Stored, error)
}

// Settings are the durations and the address of the authorization flow.
type Settings struct {
	// RedirectURL is the redirect URI registered at every provider.
	RedirectURL string
	// ReturnURLs are the only links that a flow of the app may come back to. The
	// first one is the default. A custom scheme is not safe in production: see
	// ReturnToApp.
	ReturnURLs []string
	// StateTTL is how long a user has to grant access.
	StateTTL time.Duration
	// RefreshMargin refreshes a token that is about to expire, so that it does
	// not expire during the call that uses it.
	RefreshMargin time.Duration
	// ProviderTimeout bounds the call that refreshes a token.
	ProviderTimeout time.Duration
	// RevokeTimeout bounds the revocation of a deleted connection, for which wait
	// the stop of the process and a new authorization of the same provider.
	RevokeTimeout time.Duration
}

// RefreshesPerProvider is how many refreshes of one provider run at once. Each
// holds a database connection during its call to the provider.
const RefreshesPerProvider = 2

// Clock gives the current time.
type Clock interface{ Now() time.Time }

type provider struct {
	config     *oauth2.Config
	pkce       bool
	params     map[string]string
	account    func(context.Context, *http.Client, string) (catalog.Account, error)
	secret     func(func(string) any) (string, error)
	revoke     catalog.Revoke
	configured bool
	// slots bounds the refreshes of the provider.
	slots chan struct{}
}

// Connections is the use cases of the delegated access to the providers.
type Connections struct {
	store     Store
	envelope  *crypto.Envelope
	client    *http.Client
	clock     Clock
	providers map[string]provider
	lasting   *lasting
	// revoking holds the revocations that have not ended.
	revoking revocations
	settings Settings
	logger   *slog.Logger
}

// New returns the use cases. client makes every call to a provider. getenv reads
// the client registrations that the manifests name: a provider without one stays
// in the catalogue but cannot be connected.
func New(store Store, envelope *crypto.Envelope, client *http.Client, clk Clock, declared map[string]catalog.OAuth,
	getenv func(string) string, settings Settings, logger *slog.Logger,
) *Connections {
	providers := make(map[string]provider, len(declared))
	for id, d := range declared {
		clientID, clientSecret := getenv(d.ClientIDEnv), getenv(d.ClientSecretEnv)
		// Left to guess, oauth2 sends a refused request a second time, with the
		// same code or refresh token.
		style := oauth2.AuthStyleInHeader
		if d.CredentialsInBody {
			style = oauth2.AuthStyleInParams
		}
		p := provider{
			config: &oauth2.Config{
				ClientID:     clientID,
				ClientSecret: clientSecret,
				Endpoint:     oauth2.Endpoint{AuthURL: d.AuthorizeURL, TokenURL: d.TokenURL, AuthStyle: style},
				RedirectURL:  settings.RedirectURL,
				Scopes:       d.Scopes,
			},
			pkce:       d.PKCE,
			params:     d.AuthorizeParams,
			account:    d.Account,
			secret:     d.Secret,
			revoke:     d.Revoke,
			configured: clientID != "" && clientSecret != "",
			slots:      make(chan struct{}, RefreshesPerProvider),
		}
		if !p.configured {
			logger.Warn("provider without client registration: it cannot be connected",
				slog.String("provider", id), slog.String("client_id_env", d.ClientIDEnv), slog.String("client_secret_env", d.ClientSecretEnv))
		}
		providers[id] = p
	}
	return &Connections{
		store: store, envelope: envelope, client: client, clock: clk,
		providers: providers, settings: settings, logger: logger,
		lasting: newLasting(logger),
	}
}

// Close waits for the refreshes and the revocations that go on without their
// caller, until ctx ends, and lets no other start: the process does not stop
// between the answer of a provider and its storage, nor before a deleted access
// is revoked. The store must stay open until then.
func (c *Connections) Close(ctx context.Context) { c.lasting.close(ctx) }

// withClient makes oauth2 use the client of the service.
func (c *Connections) withClient(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, c.client)
}
