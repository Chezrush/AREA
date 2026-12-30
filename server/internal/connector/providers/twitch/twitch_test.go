package twitch_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/twitch"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: twitch.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	p := built.GetProviders()[0]
	if p.GetId() != "twitch" || p.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Fatalf("provider = %v", p)
	}
	var got []string
	for _, a := range p.GetActions() {
		got = append(got, a.GetId())
	}
	for _, r := range p.GetReactions() {
		got = append(got, r.GetId()+" "+r.GetEffect().String())
	}
	if diff := cmp.Diff([]string{"stream_online", "new_follower", "send_chat_message EFFECT_NOT_IDEMPOTENT", "update_channel EFFECT_IDEMPOTENT"}, got); diff != "" {
		t.Errorf("components (-want +got):\n%s", diff)
	}
}

func TestAccount(t *testing.T) {
	f := &fake{}
	account, err := twitch.Account(context.Background(), f.client(t), "access")
	if err != nil || account != (catalog.Account{ID: "42", Label: "grace"}) {
		t.Fatalf("account = %+v, %v", account, err)
	}
	if got := f.received()[0]; got.path != "/oauth2/validate" || got.authorization != "OAuth access" {
		t.Errorf("request = %+v", got)
	}
	_, err = twitch.Account(context.Background(), (&fake{revoked: true}).client(t), "access")
	if !errors.Is(err, catalog.ErrTokenRejected) {
		t.Errorf("revoked token: %v", err)
	}
}

// poller polls one action of a fake server.
func poller(t *testing.T, f *fake, action catalog.Poll) func([]byte) catalog.Batch {
	t.Helper()
	client := f.client(t)
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := action(context.Background(), catalog.Call{Client: client, AccessToken: "access", Now: at(0)}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func ids(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, event.ExternalID)
	}
	return got
}

func TestStreamOnline(t *testing.T) {
	f := &fake{}
	f.goLive("1", -1)
	poll := poller(t, f, twitch.StreamOnline)
	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %v", ids(first))
	}

	f.goLive("2", 2)
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: "2",
		OccurredAt: at(2),
		Outputs: map[string]any{
			"channel": "Ada2", "channel_login": "ada2", "title": "Stream 2", "game": "Chess",
			"url": "https://www.twitch.tv/ada2", "started_at": "2026-12-14T10:00:02Z",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("a stream is returned twice: %v", ids(again))
	}
	got := f.received()[1]
	if got.query != "first=100&user_id=42" || got.authorization != "Bearer access" || got.clientID != "client" {
		t.Errorf("request = %+v", got)
	}
}

// The list of Twitch can miss a stream for one answer.
func TestStreamOnlineIgnoresAStreamFromBeforeTheFirstPoll(t *testing.T) {
	f := &fake{}
	f.goLive("old", -60)
	poll := poller(t, f, twitch.StreamOnline)
	cursor := poll(nil).Cursor
	listed := f.live
	f.live = nil
	cursor = poll(cursor).Cursor
	f.live = listed
	back := poll(cursor)
	if len(back.Events) != 0 {
		t.Errorf("a stream that was already live is new: %v", ids(back))
	}
	f.goLive("new", 5)
	if diff := cmp.Diff([]string{"new"}, ids(poll(back.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestStreamOnlineWithoutAnyFollowedChannel(t *testing.T) {
	poll := poller(t, &fake{}, twitch.StreamOnline)
	if batch := poll(poll(nil).Cursor); len(batch.Events) != 0 {
		t.Errorf("events = %v", ids(batch))
	}
}

func TestStreamOnlineReadsEveryPageOldestFirst(t *testing.T) {
	f := &fake{}
	poll := poller(t, f, twitch.StreamOnline)
	cursor := poll(nil).Cursor
	var want []string
	for i := range 200 {
		f.goLive(strconv.Itoa(i), i)
		want = append(want, strconv.Itoa(i))
	}
	// The number of viewers changed between two pages.
	f.live[150] = f.live[20]
	want = slices.Delete(want, 49, 50)
	if diff := cmp.Diff(want, ids(poll(cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewFollower(t *testing.T) {
	f := &fake{}
	f.follow("1", 1)
	poll := poller(t, f, twitch.NewFollower)
	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %v", ids(first))
	}

	// Two follows share the second of the newest one seen.
	f.follow("2", 1)
	f.follow("3", 2)
	next := poll(first.Cursor)
	want := []catalog.Event{
		{ExternalID: "2@2026-12-14T10:00:01Z", OccurredAt: at(1), Outputs: map[string]any{
			"follower": "Ada2", "follower_login": "ada2", "followed_at": "2026-12-14T10:00:01Z",
		}},
		{ExternalID: "3@2026-12-14T10:00:02Z", OccurredAt: at(2), Outputs: map[string]any{
			"follower": "Ada3", "follower_login": "ada3", "followed_at": "2026-12-14T10:00:02Z",
		}},
	}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("a follower is returned twice: %v", ids(again))
	}
	if got := f.received()[1]; got.query != "broadcaster_id=42&first=100" || got.clientID != "client" {
		t.Errorf("request = %+v", got)
	}

	// The newest follower leaves, then comes back.
	f.followers = f.followers[1:]
	if gone := poll(next.Cursor); len(gone.Events) != 0 {
		t.Errorf("an old follower is returned: %v", ids(gone))
	}
	f.follow("3", 9)
	if diff := cmp.Diff([]string{"3@2026-12-14T10:00:09Z"}, ids(poll(next.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewFollowerOfAChannelNobodyFollowed(t *testing.T) {
	f := &fake{}
	poll := poller(t, f, twitch.NewFollower)
	cursor := poll(nil).Cursor
	if none := poll(cursor); len(none.Events) != 0 {
		t.Errorf("events = %v", ids(none))
	}
	f.follow("1", 1)
	if got := ids(poll(cursor)); len(got) != 1 {
		t.Errorf("events = %v", got)
	}
}

func TestNewFollowerReadsSeveralPagesAndStops(t *testing.T) {
	f := &fake{}
	f.follow("old", 0)
	poll := poller(t, f, twitch.NewFollower)
	cursor := poll(nil).Cursor
	var want []string
	for i := 1; i <= 700; i++ {
		f.follow(strconv.Itoa(i), i)
		want = append(want, strconv.Itoa(i)+"@"+at(i).Format(time.RFC3339))
	}
	before := len(f.received())
	batch := poll(cursor)
	if diff := cmp.Diff(want[200:], ids(batch)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	// The validation of the token, then five pages.
	if got := len(f.received()) - before; got != 6 {
		t.Errorf("%d requests", got)
	}

	// The older followers fill more pages: the one reached ends the reading.
	for i := 701; i <= 850; i++ {
		f.follow(strconv.Itoa(i), i)
	}
	before = len(f.received())
	if got := ids(poll(batch.Cursor)); len(got) != 150 {
		t.Errorf("%d events", len(got))
	}
	if got := len(f.received()) - before; got != 3 {
		t.Errorf("%d requests", got)
	}
}

// A follow made while the pages are read shifts another one to the next page.
func TestNewFollowerReadTwiceIsReturnedOnce(t *testing.T) {
	f := &fake{}
	f.follow("old", 0)
	poll := poller(t, f, twitch.NewFollower)
	cursor := poll(nil).Cursor
	var want []string
	for i := 1; i <= 150; i++ {
		f.follow(strconv.Itoa(i), i)
		want = append(want, strconv.Itoa(i)+"@"+at(i).Format(time.RFC3339))
	}
	f.followers = slices.Insert(f.followers, 100, f.followers[99])
	if diff := cmp.Diff(want, ids(poll(cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

// Twitch answers 200 with the total only to who may not read the list.
func TestNewFollowerNeedsTheList(t *testing.T) {
	call := func(f *fake) error {
		batch, err := twitch.NewFollower(context.Background(), catalog.Call{Client: f.client(t), Now: at(0)}, nil)
		if err != nil && (batch.Cursor != nil || batch.Events != nil) {
			t.Errorf("batch = %+v with error %v", batch, err)
		}
		return err
	}
	if err := call(&fake{status: http.StatusOK, answer: `{"total":8,"data":[],"pagination":{}}`}); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("hidden list: %v", err)
	}
	if err := call(&fake{status: http.StatusOK, answer: `{}`}); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("no list: %v", err)
	}
	if err := call(&fake{status: http.StatusOK, answer: `{"total":0,"data":[],"pagination":{}}`}); err != nil {
		t.Errorf("no follower: %v", err)
	}
}

func TestEachComponentNeedsItsOwnScope(t *testing.T) {
	for component, scope := range map[string]string{
		"stream_online": "user:read:follows", "new_follower": "moderator:read:followers",
		"send_chat_message": "user:write:chat", "update_channel": "channel:manage:broadcast",
	} {
		f := &fake{scopes: []string{scope}}
		for name, err := range calls(f.client(t)) {
			if name == component && err != nil || name != component && !errors.Is(err, catalog.ErrTokenRejected) {
				t.Errorf("%s with %s only: error = %v", name, scope, err)
			}
		}
	}
}

func send(client *http.Client, channel, message string) (map[string]any, error) {
	return twitch.SendChatMessage(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Now: at(0), Params: map[string]any{"channel": channel, "message": message},
	}, "key")
}

func TestSendChatMessage(t *testing.T) {
	f := &fake{}
	outputs, err := send(f.client(t), "Ada", `Hello "all"`)
	if err != nil || outputs["message_id"] != "abc" {
		t.Fatalf("outputs = %v, %v", outputs, err)
	}
	got := f.received()
	want := request{
		method: http.MethodPost, path: "/helix/chat/messages", authorization: "Bearer secret-token", clientID: "client",
		body: `{"broadcaster_id":"7","message":"Hello \"all\"","sender_id":"42"}`,
	}
	if diff := cmp.Diff(want, got[len(got)-1], cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("request (-want +got):\n%s", diff)
	}
}

func TestSendChatMessageToAnUnknownChannel(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	if _, err := send(client, "nobody", "Hello"); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("unknown channel: %v", err)
	}
	if _, err := send(client, "ada/../x", "Hello"); apperr.From(err).Code != apperr.WorkflowInvalidParam {
		t.Errorf("unreadable channel: %v", err)
	}
	for _, r := range f.received() {
		if r.method != http.MethodGet {
			t.Errorf("a message was sent: %+v", r)
		}
	}
}

func TestSendChatMessageThatTwitchDrops(t *testing.T) {
	drop := func(code string) *fake {
		return &fake{posted: `{"data":[{"message_id":"","is_sent":false,"drop_reason":{"code":"` + code + `","message":"No."}}]}`}
	}
	for _, code := range []string{
		"msg_duplicate", "user_banned", "user_warned", "user_timed_out", "emote_only_mode", "followers_only_mode",
		"subs_only_mode", "unique_mode", "verified_account", "channel_settings", "automod_held", "msg_rejected",
		"msg_bad_characters", "banned_email_alias", "banned_phone_alias", "verified_phone_number", "channel_suspended",
	} {
		_, err := send(drop(code).client(t), "ada", "Hello")
		cause, ok := errors.AsType[twitch.DropError](err)
		if e := apperr.From(err); e.Code != apperr.ProviderRejected || e.Message == "Twitch dropped the message." || !ok || cause.Code != code {
			t.Errorf("%s: %v", code, err)
		}
	}
	_, unlisted := send(drop("a_new_one").client(t), "ada", "Hello")
	if cause, ok := errors.AsType[twitch.DropError](unlisted); apperr.From(unlisted).Code != apperr.ProviderRejected || !ok || cause.Code != "unlisted" {
		t.Errorf("unlisted code: %v", unlisted)
	}
	_, err := send(drop("slow_mode").client(t), "ada", "Hello")
	if limited, ok := errors.AsType[catalog.RateLimitedError](err); !ok || limited.RetryAfter != 120*time.Second {
		t.Errorf("slow mode: %v", err)
	}
}

// The message is posted: an error would make engine post it again.
func TestSendChatMessageAcceptedWithoutReadableAnswer(t *testing.T) {
	for _, answer := range []string{"<html>", `{"data":[]}`} {
		outputs, err := send((&fake{posted: answer}).client(t), "ada", "Hello")
		if err != nil || outputs == nil || len(outputs) != 0 {
			t.Errorf("outputs = %v, error = %v", outputs, err)
		}
	}
}

func update(client *http.Client, params map[string]any) (map[string]any, error) {
	return twitch.UpdateChannel(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Now: at(0), Params: params,
	}, "key")
}

func TestUpdateChannel(t *testing.T) {
	for name, test := range map[string]struct {
		params  map[string]any
		body    string
		outputs map[string]any
	}{
		"title only": {
			map[string]any{"title": "Endgames"},
			`{"title":"Endgames"}`,
			map[string]any{"title": "Endgames", "url": "https://www.twitch.tv/grace"},
		},
		"empty category": {
			map[string]any{"title": "Endgames", "category": " "},
			`{"title":"Endgames"}`,
			map[string]any{"title": "Endgames", "url": "https://www.twitch.tv/grace"},
		},
		"both": {
			map[string]any{"title": "Endgames", "category": "chess"},
			`{"game_id":"743","title":"Endgames"}`,
			map[string]any{"title": "Endgames", "category": "Chess", "url": "https://www.twitch.tv/grace"},
		},
		// The search does not reach it: its exact name does.
		"category past the search": {
			map[string]any{"title": "Endgames", "category": "Go"},
			`{"game_id":"65360","title":"Endgames"}`,
			map[string]any{"title": "Endgames", "category": "Go", "url": "https://www.twitch.tv/grace"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			outputs, err := update(f.client(t), test.params)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.outputs, outputs); diff != "" {
				t.Errorf("outputs (-want +got):\n%s", diff)
			}
			got := f.received()
			want := request{
				method: http.MethodPatch, path: "/helix/channels", query: "broadcaster_id=42",
				authorization: "Bearer secret-token", clientID: "client", body: test.body,
			}
			if diff := cmp.Diff(want, got[len(got)-1], cmp.AllowUnexported(request{})); diff != "" {
				t.Errorf("request (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUpdateChannelWithAnUnknownCategoryChangesNothing(t *testing.T) {
	f := &fake{}
	_, err := update(f.client(t), map[string]any{"title": "Endgames", "category": "Ches"})
	if e := apperr.From(err); e.Code != apperr.WorkflowInvalidParam || e.Message != "Twitch has no category of this name." {
		t.Errorf("error = %v", err)
	}
	for _, r := range f.received() {
		if r.method == http.MethodPatch {
			t.Errorf("the channel was changed: %+v", r)
		}
	}
}

// workflow applies the same rules when a workflow is saved.
func TestParametersRefusedOnSave(t *testing.T) {
	providers, err := catalog.Registry([]catalog.Module{{
		Manifest: twitch.Manifest, Account: twitch.Account,
		Actions:   map[string]catalog.Poll{"stream_online": twitch.StreamOnline, "new_follower": twitch.NewFollower},
		Reactions: map[string]catalog.Execute{"send_chat_message": twitch.SendChatMessage, "update_channel": twitch.UpdateChannel},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		reaction string
		params   map[string]any
		want     []string
	}{
		{"send_chat_message", map[string]any{"channel": "ada", "message": strings.Repeat("é", 500)}, nil},
		{"send_chat_message", map[string]any{"channel": "ada", "message": strings.Repeat("é", 501)}, []string{"/params/message"}},
		{"send_chat_message", map[string]any{"channel": "ada#x", "message": ""}, []string{"/params/channel", "/params/message"}},
		{"update_channel", map[string]any{"title": strings.Repeat("é", 140), "category": "Chess"}, nil},
		{"update_channel", map[string]any{"title": strings.Repeat("é", 141)}, []string{"/params/title"}},
		{"update_channel", map[string]any{"category": "Chess"}, []string{"/params/title"}},
	} {
		var got []string
		for _, field := range providers["twitch"].Reactions[test.reaction].Params.Check(test.params) {
			got = append(got, field.Pointer)
		}
		if diff := cmp.Diff(test.want, got); diff != "" {
			t.Errorf("%s %v (-want +got):\n%s", test.reaction, test.params, diff)
		}
	}
}

// calls runs every component of the provider against client.
func calls(client *http.Client) map[string]error {
	call := catalog.Call{Client: client, AccessToken: "secret-token", Now: at(0)}
	_, stream := twitch.StreamOnline(context.Background(), call, nil)
	_, follower := twitch.NewFollower(context.Background(), call, nil)
	_, chat := send(client, "ada", "Hello")
	_, channel := update(client, map[string]any{"title": "Endgames", "category": "Chess"})
	return map[string]error{"stream_online": stream, "new_follower": follower, "send_chat_message": chat, "update_channel": channel}
}

func TestFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	rejected := func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) }
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			limited, ok := errors.AsType[catalog.RateLimitedError](err)
			return ok && limited.RetryAfter == want
		}
	}
	limit := func(reset time.Time) *fake {
		return &fake{status: http.StatusTooManyRequests, header: map[string]string{"Ratelimit-Reset": strconv.FormatInt(reset.Unix(), 10)}}
	}
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"revoked token":      {&fake{revoked: true}, rejected},
		"refused by the API": {&fake{status: http.StatusUnauthorized}, rejected},
		"missing scope":      {&fake{scopes: []string{}}, rejected},
		"limit":              {limit(at(12)), waits(12 * time.Second)},
		"limit in the past":  {limit(at(-5)), waits(30 * time.Second)},
		"distant limit":      {limit(at(1_000_000)), waits(time.Hour)},
		"limit, no reset":    {&fake{status: http.StatusTooManyRequests}, waits(30 * time.Second)},
		"outage":             {&fake{status: http.StatusServiceUnavailable}, code(apperr.ProviderUnavailable)},
		"bad request":        {&fake{status: http.StatusBadRequest}, code(apperr.ProviderRejected)},
		"malformed answer":   {&fake{status: http.StatusOK, answer: "<html>"}, code(apperr.ProviderUnavailable)},
	} {
		t.Run(name, func(t *testing.T) {
			for component, err := range calls(test.fake.client(t)) {
				if err == nil || !test.want(err) || strings.Contains(fmt.Sprint(err), "secret-token") {
					t.Errorf("%s error = %v", component, err)
				}
			}
		})
	}
}

type transport func() (*http.Response, error)

func (t transport) RoundTrip(*http.Request) (*http.Response, error) { return t() }

type tooLarge struct{}

func (tooLarge) Read([]byte) (int, error) { return 0, egress.ErrResponseTooLarge }

func TestUnreachableOrUnreadable(t *testing.T) {
	answer := func(body io.Reader) transport {
		return func() (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(body)}, nil
		}
	}
	for name, test := range map[string]struct {
		transport transport
		want      apperr.Code
	}{
		"network":   {func() (*http.Response, error) { return nil, errors.New("connection reset") }, apperr.ProviderUnavailable},
		"no user":   {answer(strings.NewReader(`{"client_id":"client"}`)), apperr.ProviderUnavailable},
		"oversized": {answer(tooLarge{}), apperr.ProviderRejected},
	} {
		t.Run(name, func(t *testing.T) {
			for component, err := range calls(&http.Client{Transport: test.transport}) {
				if apperr.From(err).Code != test.want {
					t.Errorf("%s error = %v", component, err)
				}
			}
		})
	}
}
