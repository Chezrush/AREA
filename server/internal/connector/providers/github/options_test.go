package github_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// lister asks a source of a fake server.
func lister(t *testing.T, f *fake, list catalog.ListOptions) func(parent, cursor string) (catalog.OptionPage, error) {
	t.Helper()
	client := f.client(t)
	return func(parent, cursor string) (catalog.OptionPage, error) {
		return list(t.Context(), catalog.Call{Client: client, AccessToken: "access"}, parent, cursor)
	}
}

func TestRepositories(t *testing.T) {
	const next = `<https://evil.example/user/repos?page=2>; rel="next", <https://api.github.com/user/repos?page=9>; rel="last"`
	f := &fake{status: http.StatusOK, answer: `[{"id":1,"full_name":"octo/repo"},{"id":2,"full_name":"ada/site"}]`, header: map[string]string{"Link": next}}
	list := lister(t, f, github.Repositories)
	page, err := list("", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(page.Options); got != "[{octo/repo octo/repo} {ada/site ada/site}]" || page.Next != "2" {
		t.Errorf("options %s, next %q", got, page.Next)
	}

	f.header = map[string]string{"Link": `<https://api.github.com/user/repos?page=1>; rel="prev"`}
	last, err := list("", page.Next)
	if err != nil || last.Next != "" {
		t.Errorf("last page: %+v, %v", last, err)
	}
	for i, want := range []string{"1", "2"} {
		got := f.received()[i]
		query, _ := url.ParseQuery(got.query)
		if got.path != "/user/repos" || got.authorization != "Bearer access" || query.Get("page") != want ||
			query.Get("per_page") != "100" || query.Get("visibility") != "public" {
			t.Errorf("request %d = %+v", i, got)
		}
	}
}

func TestRepositoriesWithoutIssuesAreLeftOut(t *testing.T) {
	f := &fake{status: http.StatusOK, answer: `[
		{"full_name":"octo/on","has_issues":true,"archived":false,"disabled":false}, {"full_name":"octo/unsaid"},
		{"full_name":"octo/off","has_issues":false}, {"full_name":"octo/archived","has_issues":true,"archived":true},
		{"full_name":"octo/disabled","disabled":true}
	]`, header: map[string]string{"Link": `<x>; rel="next"`}}
	page, err := lister(t, f, github.Repositories)("", "")
	if err != nil || fmt.Sprint(page.Options) != "[{octo/on octo/on} {octo/unsaid octo/unsaid}]" || page.Next != "2" {
		t.Errorf("page %+v, %v", page, err)
	}
}

func TestLabels(t *testing.T) {
	f := &fake{status: http.StatusOK, answer: `[{"id":1,"name":"bug"},{"id":2,"name":"good first issue"}]`, header: map[string]string{"Link": `<x>; rel="next"`}}
	list := lister(t, f, github.Labels)
	page, err := list("octo/repo", "3")
	if err != nil || fmt.Sprint(page.Options) != "[{bug bug} {good first issue good first issue}]" || page.Next != "4" {
		t.Fatalf("page %+v, %v", page, err)
	}
	if got := f.received()[0]; got.path != "/repos/octo/repo/labels" || !strings.Contains(got.query, "page=3") {
		t.Errorf("request = %+v", got)
	}
}

// Both come from the client: neither may choose another address.
func TestOptionsRefuseWhatTheyCannotRead(t *testing.T) {
	f := &fake{status: http.StatusOK, answer: `[]`}
	labels, repositories := lister(t, f, github.Labels), lister(t, f, github.Repositories)
	for _, parent := range []string{"", "octo", "octo/..", "octo/repo/../../user", "octo/repo?x=", "{{ trigger.repository }}"} {
		if _, err := labels(parent, ""); apperr.From(err).Code != apperr.RequestInvalid {
			t.Errorf("parent %q: %v", parent, err)
		}
	}
	for _, cursor := range []string{"0", "-1", "1001", "2&visibility=all", "https://evil.example"} {
		if _, err := repositories("", cursor); apperr.From(err).Code != apperr.RequestInvalid {
			t.Errorf("cursor %q: %v", cursor, err)
		}
	}
	if sent := f.received(); len(sent) != 0 {
		t.Errorf("requests = %+v", sent)
	}
}

func TestOptionsFailures(t *testing.T) {
	for name, list := range map[string]catalog.ListOptions{"repositories": github.Repositories, "labels": github.Labels} {
		t.Run(name, func(t *testing.T) {
			_, err := lister(t, &fake{status: http.StatusUnauthorized}, list)("octo/repo", "")
			if !errors.Is(err, catalog.ErrTokenRejected) {
				t.Errorf("401: %v", err)
			}
			limited := &fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "7"}}
			_, err = lister(t, limited, list)("octo/repo", "")
			if wait, ok := errors.AsType[catalog.RateLimitedError](err); !ok || wait.RetryAfter != 7*time.Second {
				t.Errorf("429: %v", err)
			}
			for want, f := range map[apperr.Code]*fake{
				apperr.ProviderRejected:    {status: http.StatusNotFound},
				apperr.ProviderUnavailable: {status: http.StatusOK, answer: `{"not":"a list"}`},
			} {
				if _, err := lister(t, f, list)("octo/repo", ""); apperr.From(err).Code != want {
					t.Errorf("status %d: %v, want %s", f.status, err, want)
				}
			}
		})
	}
}
