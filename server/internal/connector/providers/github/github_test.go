package github_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: github.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	provider := built.GetProviders()[0]
	if provider.GetId() != "github" || provider.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Fatalf("provider = %v", provider)
	}
}

func TestAccount(t *testing.T) {
	f := &fake{}
	account, err := github.Account(context.Background(), f.client(t), "access")
	if err != nil {
		t.Fatal(err)
	}
	if want := (catalog.Account{ID: "42", Label: "ada"}); account != want {
		t.Errorf("account = %+v, want %+v", account, want)
	}
	if got := f.received()[0]; got.path != "/user" || got.authorization != "Bearer access" {
		t.Errorf("request = %+v", got)
	}
}

func TestAccountFailures(t *testing.T) {
	for name, f := range map[string]*fake{
		"revoked token": {status: http.StatusUnauthorized},
		"refused":       {status: http.StatusForbidden},
		"no id":         {status: http.StatusOK, answer: `{}`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := github.Account(context.Background(), f.client(t), "access")
			if err == nil {
				t.Fatal("no error")
			}
			if errors.Is(err, catalog.ErrTokenRejected) != (name == "revoked token") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

// poller polls one repository of a fake server.
func poller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	client := f.client(t)
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := github.NewIssue(context.Background(), catalog.Call{
			Client: client, AccessToken: "access", Params: map[string]any{"repository": "octo/repo"},
		}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func numbers(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, fmt.Sprint(event.Outputs["issue_number"]))
	}
	return got
}

func TestNewIssue(t *testing.T) {
	f := &fake{}
	f.open(false, "old issue")
	f.open(true, "old pull request")
	poll := poller(t, f)

	first := poll(nil)
	if len(first.Events) != 0 || first.HasMore {
		t.Fatalf("the first poll replays the past: %v", numbers(first))
	}

	unchanged := poll(first.Cursor)
	if len(unchanged.Events) != 0 || !bytes.Equal(unchanged.Cursor, first.Cursor) {
		t.Errorf("unchanged = %v %s", numbers(unchanged), unchanged.Cursor)
	}
	if got := f.received()[1].ifNoneMatch; got == "" || !strings.Contains(string(first.Cursor), strings.Trim(got, `"`)) {
		t.Errorf("If-None-Match = %q", got)
	}

	f.open(false, "crash\x00 report")
	f.open(true, "new pull request")
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: "1003",
		OccurredAt: time.Date(2026, 12, 14, 10, 0, 3, 0, time.UTC),
		Outputs: map[string]any{
			"repository": "octo/repo", "issue_number": "3", "title": "crash report", "body": "",
			"author": "ada", "url": "https://github.com/octo/repo/issues/3", "created_at": "2026-12-14T10:00:03Z",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("the issue is returned twice: %v", numbers(again))
	}
}

func TestNewIssueOfAnEmptyRepository(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	first := poll(nil)
	f.open(false, "first ever")
	if got := numbers(poll(first.Cursor)); !cmp.Equal(got, []string{"1"}) {
		t.Errorf("events = %v", got)
	}
}

func TestNewIssueInSeveralBatches(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	var want []string
	for i := 1; i <= 25; i++ {
		f.open(false, "issue")
		want = append(want, fmt.Sprint(i))
	}
	var got []string
	for range 3 {
		batch := poll(cursor)
		cursor = batch.Cursor
		got = append(got, numbers(batch)...)
		if batch.HasMore != (len(got) < len(want)) {
			t.Errorf("HasMore = %v after %d events", batch.HasMore, len(got))
		}
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewIssueSkipsTheOldestPastItsBound(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	for range 105 {
		f.open(false, "issue")
	}
	batch := poll(cursor)
	if got := numbers(batch); got[0] != "6" || !batch.HasMore {
		t.Errorf("events = %v, HasMore = %v", got, batch.HasMore)
	}
}

func TestNewIssueWithAnUnreadableCursor(t *testing.T) {
	f := &fake{}
	f.open(false, "old")
	batch := poller(t, f)([]byte("not a cursor"))
	if len(batch.Events) != 0 || !strings.Contains(string(batch.Cursor), `"last":1`) {
		t.Errorf("batch = %v %s", numbers(batch), batch.Cursor)
	}
}

func TestNewIssueAfterAnEditOnly(t *testing.T) {
	f := &fake{header: map[string]string{}}
	f.open(false, "old")
	poll := poller(t, f)
	first := poll(nil)
	f.header["X-Test-Edit"] = "edited"
	next := poll(first.Cursor)
	if len(next.Events) != 0 || bytes.Equal(next.Cursor, first.Cursor) {
		t.Errorf("events = %v, cursor = %s", numbers(next), next.Cursor)
	}
}

func TestNewIssueOpenedBetweenTwoPages(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	for range 12 {
		f.open(false, "issue")
	}
	// It shifts the last issue of the first page to the second one.
	f.afterPage = func() {
		f.afterPage = nil
		f.add(false, "late")
	}
	var got []string
	for range 2 {
		batch := poll(cursor)
		cursor = batch.Cursor
		got = append(got, numbers(batch)...)
	}
	want := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

type oversized struct{}

func (oversized) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(tooLarge{})}, nil
}

type tooLarge struct{}

func (tooLarge) Read([]byte) (int, error) { return 0, egress.ErrResponseTooLarge }

func TestNewIssueWithAnOversizedAnswerIsNotRetried(t *testing.T) {
	_, err := github.NewIssue(context.Background(), catalog.Call{
		Client: &http.Client{Transport: oversized{}}, Params: params("octo/repo", "1"),
	}, nil)
	if apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("error = %v", err)
	}
}

func TestCommentAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := comment((&fake{status: http.StatusCreated, answer: "<html>"}).client(t), params("octo/repo", "1"))
	if err != nil || len(outputs) != 0 {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}

func comment(client *http.Client, params map[string]any) (map[string]any, error) {
	return github.CommentIssue(context.Background(), catalog.Call{Client: client, AccessToken: "access", Params: params}, "run:node")
}

func params(repository, number string) map[string]any {
	return map[string]any{"repository": repository, "issue_number": number, "body": "thanks"}
}

func TestCommentIssue(t *testing.T) {
	f := &fake{}
	outputs, err := comment(f.client(t), params("octo/re.po_-", "12"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"comment_id": "7", "url": "https://github.com/octo/repo/issues/1#issuecomment-7"}
	if diff := cmp.Diff(want, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	got := []request{{
		method: http.MethodPost, path: "/repos/octo/re.po_-/issues/12/comments",
		authorization: "Bearer access", body: `{"body":"thanks"}`,
	}}
	if diff := cmp.Diff(got, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestInvalidParamsSendNothing(t *testing.T) {
	for name, p := range map[string]map[string]any{
		"no repository": params("", "1"),
		"no name":       params("octo", "1"),
		"dot":           params("octo/.", "1"),
		"dot dot":       params("octo/..", "1"),
		"deeper path":   params("octo/repo/issues", "1"),
		"query":         params("octo/repo?x=1", "1"),
		"escape":        params("octo/%2e%2e", "1"),
		"number zero":   params("octo/repo", "0"),
		"number path":   params("octo/repo", "1/../2"),
		"no number":     params("octo/repo", ""),
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			_, err := comment(f.client(t), p)
			if apperr.From(err).Code != apperr.WorkflowInvalidParam {
				t.Errorf("error = %v", err)
			}
			if len(f.received()) != 0 {
				t.Error("a request was sent")
			}
		})
	}
}

func TestFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	rejected := func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) }
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			var limited catalog.RateLimitedError
			return errors.As(err, &limited) && limited.RetryAfter == want
		}
	}
	const date = "Mon, 14 Dec 2026 10:00:00 GMT"
	reset := fmt.Sprint(time.Date(2026, 12, 14, 10, 5, 0, 0, time.UTC).Unix())
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"revoked token": {&fake{status: http.StatusUnauthorized}, rejected},
		"forbidden":     {&fake{status: http.StatusForbidden, answer: `{"message":"Resource not accessible"}`}, code(apperr.ProviderRejected)},
		"not found":     {&fake{status: http.StatusNotFound}, code(apperr.ProviderRejected)},
		"moved": {
			&fake{status: http.StatusMovedPermanently, header: map[string]string{"Location": "https://example.org/"}},
			code(apperr.ProviderRejected),
		},
		"outage": {&fake{status: http.StatusBadGateway}, code(apperr.ProviderUnavailable)},
		"too many requests": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "30"}},
			waits(30 * time.Second),
		},
		"hourly limit": {
			&fake{status: http.StatusForbidden, header: map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": reset, "Date": date}},
			waits(5 * time.Minute),
		},
		"secondary limit": {
			&fake{status: http.StatusForbidden, answer: `{"message":"You have exceeded a secondary rate limit."}`},
			waits(time.Minute),
		},
		"endless limit": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "999999999999"}},
			waits(time.Hour),
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := test.fake.client(t)
			_, pollErr := github.NewIssue(context.Background(), catalog.Call{Client: client, Params: params("octo/repo", "1")}, nil)
			_, pullErr := github.NewPullRequest(context.Background(), catalog.Call{Client: client, Params: params("octo/repo", "1")}, nil)
			_, commitErr := github.NewCommit(context.Background(), catalog.Call{Client: client, Params: params("octo/repo", "1")}, nil)
			_, releaseErr := github.NewRelease(context.Background(), catalog.Call{Client: client, Params: params("octo/repo", "1")}, nil)
			_, commentErr := comment(client, params("octo/repo", "1"))
			_, labelErr := addLabel(client, "1", "bug")
			_, createErr := createIssue(client, "Title", "")
			for kind, err := range map[string]error{"create": createErr, "label": labelErr, "poll": pollErr, "releases": releaseErr, "commits": commitErr, "pull requests": pullErr, "comment": commentErr} {
				if err == nil || !test.want(err) {
					t.Errorf("%s error = %v", kind, err)
				}
			}
		})
	}
}

type failing struct{}

func (failing) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection reset")
}

func TestNetworkFailure(t *testing.T) {
	_, err := comment(&http.Client{Transport: failing{}}, params("octo/repo", "1"))
	if apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("error = %v", err)
	}
}

func TestNewIssueWithAnUnreadableAnswer(t *testing.T) {
	f := &fake{status: http.StatusOK, answer: "{"}
	_, err := github.NewIssue(context.Background(), catalog.Call{
		Client: f.client(t), AccessToken: "access", Params: map[string]any{"repository": "octo/repo"},
	}, nil)
	// The code alone would also match a failure to reach GitHub.
	if e := apperr.From(err); e.Code != apperr.ProviderUnavailable || !strings.Contains(e.Message, "unreadable") {
		t.Errorf("error = %v", err)
	}
}
