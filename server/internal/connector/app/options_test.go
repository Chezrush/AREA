package app_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// listing is a Runner whose provider "fake" has three sources, and "open", which
// needs no connection, one.
type listing struct {
	*fixture
	runner *app.Runner
	// list is what the sources do, and calls what they were asked.
	list  func(ctx context.Context, call catalog.Call, parent, cursor string) (catalog.OptionPage, error)
	calls []string
}

func newListing(t *testing.T) *listing {
	t.Helper()
	l := &listing{fixture: newFixture(t)}
	handler := func(ctx context.Context, call catalog.Call, parent, cursor string) (catalog.OptionPage, error) {
		l.calls = append(l.calls, parent+"/"+cursor)
		return l.list(ctx, call, parent, cursor)
	}
	module := func(id, auth string) catalog.Module {
		return catalog.Module{
			Manifest: []byte(`
id: ` + id + `
manifest_version: 1
name: { en: Fake, fr: Factice }
category: dev
display: { mark: Fk, color: cassis }
auth: ` + auth + `
option_sources:
  - { source: ` + id + `.lists }
  - { source: ` + id + `.others }
  - { source: ` + id + `.items, needs_parent: true }
reactions:
  - id: ping
    description: { en: Ping, fr: Ping }
    side_effect: false
    params: { type: object }
`),
			Reactions: map[string]catalog.Execute{"ping": func(context.Context, catalog.Call, string) (map[string]any, error) { return nil, nil }},
			Options:   map[string]catalog.ListOptions{id + ".lists": handler, id + ".others": handler, id + ".items": handler},
		}
	}
	providers, err := catalog.Registry([]catalog.Module{
		module("fake", "{ type: oauth2, authorize_url: https://fake.example/a, token_url: https://fake.example/t, client_id_env: A, client_secret_env: B }"),
		module("open", "{ type: none }"),
	})
	if err != nil {
		t.Fatal(err)
	}
	l.runner = app.NewRunner(l.connections, l.store, providers, app.RunSettings{
		OptionsTimeout: time.Second, OptionsTTL: time.Minute, OptionsCapacity: 1000,
	})
	return l
}

func (l *listing) ask() app.OptionQuery {
	return app.OptionQuery{UserID: l.user, ProviderID: "fake", Source: "fake.lists"}
}

func (l *listing) options(t *testing.T, ask app.OptionQuery) (values, next string) {
	t.Helper()
	options, next, err := l.runner.Options(context.Background(), ask)
	if err != nil {
		t.Fatalf("Options(%+v): %v", ask, err)
	}
	var all []string
	for _, option := range options {
		all = append(all, option.Value)
	}
	return strings.Join(all, ","), next
}

func choices(values ...string) []catalog.Option {
	options := make([]catalog.Option, len(values))
	for i, value := range values {
		options[i] = catalog.Option{Value: value, Label: "Label of " + value}
	}
	return options
}

// threePages is a provider with the choices a to f, two by page.
func threePages(_ context.Context, _ catalog.Call, _, cursor string) (catalog.OptionPage, error) {
	switch cursor {
	case "":
		return catalog.OptionPage{Options: choices("a", "b"), Next: "2"}, nil
	case "2":
		return catalog.OptionPage{Options: choices("c", "d"), Next: "3"}, nil
	}
	return catalog.OptionPage{Options: choices("e", "f")}, nil
}

func TestOptionsArePagedWhateverTheProviderPages(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = threePages
	for limit, want := range map[int]string{1: "a|b|c|d|e|f", 2: "a,b|c,d|e,f", 3: "a,b,c|d,e,f", 5: "a,b,c,d,e|f", 6: "a,b,c,d,e,f", 100: "a,b,c,d,e,f", 0: "a,b,c,d,e,f"} {
		ask := l.ask()
		ask.Limit = limit
		var pages []string
		for {
			values, next := l.options(t, ask)
			pages = append(pages, values)
			if ask.Cursor = next; next == "" || len(pages) > 6 {
				break
			}
		}
		if got := strings.Join(pages, "|"); got != want {
			t.Errorf("limit %d: %s, want %s", limit, got, want)
		}
	}
}

// The choices found are given whatever becomes of the page after them.
func TestALaterPageThatFailsLosesNothing(t *testing.T) {
	broken := func(ctx context.Context, call catalog.Call, parent, cursor string) (catalog.OptionPage, error) {
		if cursor == "3" {
			return catalog.OptionPage{}, catalog.RateLimitedError{RetryAfter: time.Second}
		}
		return threePages(ctx, call, parent, cursor)
	}
	for limit, want := range map[int]struct {
		values string
		calls  int
	}{2: {"a,b", 1}, 4: {"a,b,c,d", 2}, 5: {"a,b,c,d", 3}} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			l := newListing(t)
			l.connect(t, "fake")
			l.list = broken
			ask := l.ask()
			ask.Limit = limit
			values, next := l.options(t, ask)
			// A page that is full does not read the next one.
			if values != want.values || next == "" || len(l.calls) != want.calls {
				t.Fatalf("options %s, next %q after %d calls", values, next, len(l.calls))
			}
			if limit == 2 {
				return
			}
			ask.Cursor = next
			_, _, err := l.runner.Options(context.Background(), ask)
			wantCode(t, err, apperr.ProviderRateLimited)
			l.list = threePages
			if rest, last := l.options(t, ask); rest != "e,f" || last != "" {
				t.Errorf("then %s, %q", rest, last)
			}
		})
	}
}

func TestTheSourcesOfAProviderAreKeptApart(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	for _, source := range []string{"fake.lists", "fake.others", "fake.lists"} {
		l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
			return catalog.OptionPage{Options: choices("of " + source)}, nil
		}
		ask := l.ask()
		ask.Source = source
		if got, _ := l.options(t, ask); got != "of "+source {
			t.Errorf("%s: %s", source, got)
		}
	}
	if len(l.calls) != 2 {
		t.Errorf("the provider was asked %d times for two sources", len(l.calls))
	}
}

func TestOptionsAreSearchedByLabelAndValue(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
		return catalog.OptionPage{Options: []catalog.Option{{Value: "1", Label: "Été"}, {Value: "octo/AREA", Label: "area"}, {Value: "3", Label: "Winter"}}}, nil
	}
	for search, want := range map[string]string{"": "1,octo/AREA,3", "été": "1", "OCTO": "octo/AREA", "er": "3", "none": ""} {
		ask := l.ask()
		ask.Search = search
		if got, next := l.options(t, ask); got != want || next != "" {
			t.Errorf("%q: %s, %q", search, got, next)
		}
	}
	if len(l.calls) != 1 {
		t.Errorf("the provider was asked %d times", len(l.calls))
	}
}

// A search through a long list answers after a few pages, and goes on from there.
func TestASearchReadsABoundedPartOfTheProvider(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(_ context.Context, _ catalog.Call, _, cursor string) (catalog.OptionPage, error) {
		if len(cursor) == 7 {
			return catalog.OptionPage{Options: choices("needle")}, nil
		}
		return catalog.OptionPage{Options: choices("hay"), Next: cursor + "x"}, nil
	}
	ask := l.ask()
	ask.Search = "needle"
	first, next := l.options(t, ask)
	if first != "" || next == "" || len(l.calls) != 5 {
		t.Fatalf("first page: %q, %q after %d calls", first, next, len(l.calls))
	}
	ask.Cursor = next
	if second, last := l.options(t, ask); second != "needle" || last != "" {
		t.Errorf("second page: %q, %q", second, last)
	}
}

func TestOptionsOfAParent(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	var call catalog.Call
	l.list = func(_ context.Context, given catalog.Call, parent, _ string) (catalog.OptionPage, error) {
		call = given
		return catalog.OptionPage{Options: choices("of " + parent)}, nil
	}
	ask := l.ask()
	ask.Source, ask.Parent = "fake.items", "work"
	if got, _ := l.options(t, ask); got != "of work" {
		t.Errorf("options: %s", got)
	}
	if call.AccessToken != "access-1" || call.Client == nil || !call.Now.Equal(l.clock.Now()) {
		t.Errorf("call: %+v", call)
	}
	ask.Parent = "home"
	if got, _ := l.options(t, ask); got != "of home" {
		t.Errorf("options of another parent: %s", got)
	}
	// A source without parent does not see one.
	ask.Source = "fake.lists"
	if got, _ := l.options(t, ask); got != "of " {
		t.Errorf("options without parent: %s", got)
	}
}

func TestOptionsAreKeptForAShortTime(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(_ context.Context, call catalog.Call, _, _ string) (catalog.OptionPage, error) {
		return catalog.OptionPage{Options: choices(call.AccessToken)}, nil
	}
	l.options(t, l.ask())
	l.clock.Advance(59 * time.Second)
	l.options(t, l.ask())
	if len(l.calls) != 1 {
		t.Fatalf("the provider was asked %d times in a minute", len(l.calls))
	}
	l.clock.Advance(time.Second)
	l.options(t, l.ask())
	if len(l.calls) != 2 {
		t.Errorf("the provider was asked %d times after a minute", len(l.calls))
	}

	// Another user has their own, and so has another account of the same user.
	owner := l.user
	l.user = uuid.NewV7()
	l.connect(t, "fake")
	if got, _ := l.options(t, l.ask()); got != "access-2" {
		t.Errorf("another user reads %s", got)
	}
	l.user = owner
	l.account = "43"
	l.connect(t, "fake")
	if got, _ := l.options(t, l.ask()); got != "access-3" {
		t.Errorf("another account reads %s", got)
	}
}

func TestTheOptionsKeptAreBounded(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(_ context.Context, _ catalog.Call, parent, _ string) (catalog.OptionPage, error) {
		size := 300
		if parent == "huge" {
			size = 2000
		}
		return catalog.OptionPage{Options: choices(strings.Fields(strings.Repeat("x ", size))...)}, nil
	}
	read := func(parent string) int {
		before := len(l.calls)
		ask := l.ask()
		ask.Source, ask.Parent = "fake.items", parent
		l.options(t, ask)
		return len(l.calls) - before
	}
	for _, parent := range []string{"1", "2", "3"} {
		read(parent)
	}
	if read("2") != 0 || read("4") != 1 || read("2") != 0 || read("1") != 1 {
		t.Errorf("the oldest page leaves first: %q", l.calls)
	}
	for range 2 {
		if read("huge") != 1 {
			t.Errorf("a page above the capacity is not kept: %q", l.calls)
		}
	}
}

func TestOptionsWithoutAUsableConnection(t *testing.T) {
	l := newListing(t)
	l.list = threePages
	_, _, err := l.runner.Options(context.Background(), l.ask())
	wantCode(t, err, apperr.ConnectionNotFound)

	l.connect(t, "fake")
	l.options(t, l.ask())
	// The provider refuses the token: the choices kept are not shown any more.
	l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
		return catalog.OptionPage{}, fmt.Errorf("list: %w", catalog.ErrTokenRejected)
	}
	refused := l.ask()
	refused.Source, refused.Parent = "fake.items", "x"
	_, _, err = l.runner.Options(context.Background(), refused)
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	_, _, err = l.runner.Options(context.Background(), l.ask())
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if c := l.fixture.list(t)[0]; c.Status != app.StatusNeedsReauth || c.StatusReason != app.ReasonRevoked {
		t.Errorf("connection: %+v", c)
	}

	// A provider without authentication needs none.
	l.list = threePages
	if got, _ := l.options(t, app.OptionQuery{UserID: uuid.NewV7(), ProviderID: "open", Source: "open.lists", Limit: 2}); got != "a,b" {
		t.Errorf("open: %s", got)
	}
}

func TestOptionsWithATokenThatIsRefusedOnce(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	var used []string
	l.list = func(ctx context.Context, call catalog.Call, parent, cursor string) (catalog.OptionPage, error) {
		used = append(used, call.AccessToken)
		if call.AccessToken == "access-1" {
			return catalog.OptionPage{}, catalog.ErrTokenRejected
		}
		return threePages(ctx, call, parent, cursor)
	}
	if got, _ := l.options(t, l.ask()); got != "a,b,c,d,e,f" {
		t.Errorf("options: %s", got)
	}
	// The pages that follow use the new token at once.
	if got := strings.Join(used, " "); got != "access-1 access-2 access-2 access-2" {
		t.Errorf("tokens: %s", got)
	}
}

func TestOptionsThatCannotBeAsked(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = threePages
	for name, test := range map[string]struct {
		change func(*app.OptionQuery)
		want   apperr.Code
	}{
		"unknown service":     {func(q *app.OptionQuery) { q.ProviderID = "nope" }, apperr.OptionsUnknownSource},
		"unknown source":      {func(q *app.OptionQuery) { q.Source = "fake.nope" }, apperr.OptionsUnknownSource},
		"of another service":  {func(q *app.OptionQuery) { q.Source = "open.lists" }, apperr.OptionsUnknownSource},
		"no parent":           {func(q *app.OptionQuery) { q.Source = "fake.items" }, apperr.RequestInvalid},
		"long parent":         {func(q *app.OptionQuery) { q.Source, q.Parent = "fake.items", strings.Repeat("x", 3000) }, apperr.RequestInvalid},
		"long search":         {func(q *app.OptionQuery) { q.Search = strings.Repeat("x", 500) }, apperr.RequestInvalid},
		"negative limit":      {func(q *app.OptionQuery) { q.Limit = -1 }, apperr.RequestInvalid},
		"limit above 100":     {func(q *app.OptionQuery) { q.Limit = 101 }, apperr.RequestInvalid},
		"unreadable cursor":   {func(q *app.OptionQuery) { q.Cursor = "%%%" }, apperr.RequestInvalid},
		"cursor of something": {func(q *app.OptionQuery) { q.Cursor = "bm90IGpzb24" }, apperr.RequestInvalid},
		"negative cursor":     {func(q *app.OptionQuery) { q.Cursor = "eyJpIjotMX0" }, apperr.RequestInvalid},
		"long cursor":         {func(q *app.OptionQuery) { q.Cursor = strings.Repeat("A", 513) }, apperr.RequestInvalid},
	} {
		ask := l.ask()
		test.change(&ask)
		if _, _, err := l.runner.Options(context.Background(), ask); apperr.From(err).Code != test.want {
			t.Errorf("%s: %v, want %s", name, err, test.want)
		}
	}
	if len(l.calls) != 0 {
		t.Errorf("the provider was asked: %q", l.calls)
	}
}

func TestFailuresOfAnOptionSource(t *testing.T) {
	for name, test := range map[string]struct {
		err  error
		want apperr.Code
		wait time.Duration
	}{
		"rate limit":            {catalog.RateLimitedError{RetryAfter: 7 * time.Second}, apperr.ProviderRateLimited, 7 * time.Second},
		"rate limit, no delay":  {catalog.RateLimitedError{}, apperr.ProviderRateLimited, time.Minute},
		"outage":                {apperr.New(apperr.ProviderUnavailable, "down"), apperr.ProviderUnavailable, 0},
		"refusal":               {apperr.New(apperr.ProviderRejected, "no"), apperr.ProviderRejected, 0},
		"bug that quotes a key": {errors.New("access-1 failed"), apperr.ServerInternal, 0},
	} {
		t.Run(name, func(t *testing.T) {
			l := newListing(t)
			l.connect(t, "fake")
			l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
				return catalog.OptionPage{}, test.err
			}
			_, _, err := l.runner.Options(context.Background(), l.ask())
			wantCode(t, err, test.want)
			if limited, ok := errors.AsType[catalog.RateLimitedError](err); ok != (test.wait > 0) || limited.RetryAfter != test.wait {
				t.Errorf("wait %v, want %v", limited.RetryAfter, test.wait)
			}
			if logs := l.logs.String(); strings.Contains(logs, "access-1") {
				t.Errorf("the logs hold the token: %s", logs)
			}
			// A failure is not kept.
			l.list = threePages
			l.options(t, l.ask())
		})
	}
}

func TestASlowOptionSourceIsStopped(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(ctx context.Context, _ catalog.Call, _, _ string) (catalog.OptionPage, error) {
		<-ctx.Done()
		return catalog.OptionPage{}, ctx.Err()
	}
	_, _, err := l.runner.Options(context.Background(), l.ask())
	wantCode(t, err, apperr.ProviderUnavailable)
}

// The user stops waiting for a slow refresh, whose answer is still stored.
func TestASlowRefreshDoesNotKeepTheOptionsWaiting(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = threePages
	l.clock.Advance(2 * time.Hour)
	arrived, release := l.hang(t)
	started := time.Now()
	_, _, err := l.runner.Options(context.Background(), l.ask())
	wantCode(t, err, apperr.ProviderUnavailable)
	if waited := time.Since(started); waited > 3*time.Second || len(arrived) != 1 {
		t.Errorf("answered after %v, %d refreshes", waited, len(arrived))
	}
	release()
	l.connections.Wait()
	l.options(t, l.ask())
	if used := l.provider.usedRefreshTokens(); len(used) != 1 {
		t.Errorf("refreshes: %v", used)
	}
}

func TestOnlyUsableOptionsAreGiven(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
		return catalog.OptionPage{Options: []catalog.Option{
			{Value: "", Label: "no value"},
			{Value: "nul\x00", Label: "null"},
			{Value: strings.Repeat("x", 1025), Label: "long"},
			{Value: "1", Label: " \x00 "},
			{Value: "2", Label: "\xff " + strings.Repeat("é", 300)},
		}}, nil
	}
	options, _, err := l.runner.Options(context.Background(), l.ask())
	if err != nil || len(options) != 2 {
		t.Fatalf("Options() = %+v, %v", options, err)
	}
	if options[0].Label != "1" || len([]rune(options[1].Label)) != 200 || strings.Contains(options[1].Label, "\xff") {
		t.Errorf("labels: %+v", options)
	}
}

func TestAProviderPageNameThatFitsNoCursor(t *testing.T) {
	l := newListing(t)
	l.connect(t, "fake")
	l.list = func(context.Context, catalog.Call, string, string) (catalog.OptionPage, error) {
		return catalog.OptionPage{Options: choices("a", "b"), Next: strings.Repeat("x", 600)}, nil
	}
	ask := l.ask()
	ask.Limit = 1
	if _, next := l.options(t, ask); next == "" {
		t.Error("a position in the first page has no cursor")
	}
	ask.Limit, ask.Search = 100, "none"
	if _, _, err := l.runner.Options(context.Background(), ask); err == nil || slog.AnyValue(err).String() == "" {
		t.Error("a cursor above the contract was given")
	}
}
