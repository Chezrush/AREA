package providers_test

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
	"github.com/Chezrush/AREA/server/internal/connector/providers/ai"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
)

// modules lists what connector registers: All, and the AI provider, whose
// catalogue depends on the prompt files (ADR 0015).
func modules(t *testing.T) []catalog.Module {
	t.Helper()
	assistant, err := ai.Load("../../../../prompts", "deterministic")
	if err != nil {
		t.Fatal(err)
	}
	return append(providers.All(), assistant)
}

type unavailable struct{}

func (unavailable) RoundTrip(*http.Request) (*http.Response, error) {
	answer := httptest.NewRecorder()
	answer.WriteHeader(http.StatusBadGateway)
	return answer.Result(), nil
}

// The status is what the logs say of a refused call.
func TestEveryProviderKeepsTheStatusOfARefusal(t *testing.T) {
	client := &http.Client{Transport: unavailable{}}
	check := func(what string, err error) {
		t.Helper()
		var status catalog.StatusError
		if !errors.As(err, &status) || status != http.StatusBadGateway {
			t.Errorf("%s: error %v holds no status", what, err)
		}
	}
	for _, module := range modules(t) {
		if module.Account == nil { // no account to ask for, as AI or Text
			continue
		}
		_, err := module.Account(context.Background(), client, "token")
		check("account", err)
	}
	_, err := discord.SendMessage(context.Background(), catalog.Call{Client: client, Secret: "https://discord.com/api/webhooks/1/a"}, "") //nolint:gosec // G101: a made-up webhook
	check("discord webhook", err)
}

// connector refuses to start on an invalid manifest: this finds it first.
func TestEveryRegisteredManifestIsValid(t *testing.T) {
	if _, err := catalog.Build(modules(t)); err != nil {
		t.Fatal(err)
	}
}

// What the screens propose for a parameter is read at the provider: a provider
// without a list has none to ask, and connector answers options.unknown_source.
func TestTheOptionSourcesOfEachProvider(t *testing.T) {
	handlers, err := catalog.Registry(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string][]string{
		"discord": nil, "github": {"github.labels", "github.repositories"}, "google": {"google.mail_labels"},
		"microsoft": nil, "spotify": nil, "twitch": nil,
	} {
		if got := slices.Sorted(maps.Keys(handlers[id].Options)); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

// The user is told what is left to do at a provider that cannot revoke: a new one
// states here which it is.
func TestTheProvidersThatRevoke(t *testing.T) {
	declared, err := catalog.OAuthProviders(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{"discord": true, "github": true, "google": true, "microsoft": false, "spotify": false, "twitch": false} {
		if got := declared[id].Revoke != nil; got != want {
			t.Errorf("%s revokes: %t, want %t", id, got, want)
		}
	}
}

// Such a parameter says where the data of the user goes, or comes from. An imported
// file cannot fill it: without the mark, it could send them to somebody else.
func TestThePersonalParameters(t *testing.T) {
	built, err := catalog.Build(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	note := func(component string, schema *structpb.Struct) {
		for name, param := range schema.GetFields()["properties"].GetStructValue().GetFields() {
			if param.GetStructValue().GetFields()["personal"].GetBoolValue() {
				got = append(got, component+"."+name)
			}
		}
	}
	for _, p := range built.GetProviders() {
		for _, action := range p.GetActions() {
			note(p.GetId()+"/"+action.GetId(), action.GetParamsSchema())
		}
		for _, reaction := range p.GetReactions() {
			note(p.GetId()+"/"+reaction.GetId(), reaction.GetParamsSchema())
		}
	}
	slices.Sort(got)
	want := []string{
		"github/add_label.repository", "github/comment_issue.repository", "github/create_issue.repository",
		"github/new_commit.repository", "github/new_issue.repository", "github/new_pull_request.repository", "github/new_release.repository",
		"google/append_row.spreadsheet", "google/new_file.folder", "google/send_email.to",
		"microsoft/save_file.folder", "microsoft/send_email.to",
		"spotify/add_to_playlist.playlist", "twitch/send_chat_message.channel",
	}
	if !slices.Equal(got, want) {
		t.Errorf("personal parameters:\n%q, want\n%q", got, want)
	}
}

// The clients show what a service may do from the catalogue only.
func TestEveryRequestedScopeIsPutIntoWords(t *testing.T) {
	built, err := catalog.Build(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	declared, err := catalog.OAuthProviders(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range built.GetProviders() {
		worded := map[string]bool{}
		for _, permission := range p.GetPermissions() {
			worded[permission.GetScope()] = permission.GetDescription().GetEn() != "" && permission.GetDescription().GetFr() != ""
		}
		for _, scope := range declared[p.GetId()].Scopes {
			if !worded[scope] {
				t.Errorf("%s: the scope %q has no wording in en and fr", p.GetId(), scope)
			}
		}
	}
}

// A component without handler would be shown to users and fail at run time.
func TestEveryDeclaredComponentHasAHandler(t *testing.T) {
	for _, module := range modules(t) {
		built, err := catalog.Build([]catalog.Module{module})
		if err != nil {
			t.Fatal(err)
		}
		p := built.GetProviders()[0]
		for _, a := range p.GetActions() {
			if module.Actions[a.GetId()] == nil {
				t.Errorf("%s: action %q has no handler", p.GetId(), a.GetId())
			}
		}
		for _, r := range p.GetReactions() {
			if module.Reactions[r.GetId()] == nil {
				t.Errorf("%s: reaction %q has no handler", p.GetId(), r.GetId())
			}
		}
		if len(module.Actions) != len(p.GetActions()) || len(module.Reactions) != len(p.GetReactions()) {
			t.Errorf("%s: a handler has no declaration in the manifest", p.GetId())
		}
	}
}
