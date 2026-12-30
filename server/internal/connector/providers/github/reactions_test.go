package github_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func createIssue(client *http.Client, title, body string) (map[string]any, error) {
	return github.CreateIssue(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Params: map[string]any{"repository": "octo/repo", "title": title, "body": body},
	}, "run:node")
}

func TestCreateIssue(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	outputs, err := createIssue(client, " Build failed\r\nagain ", "See {{ this }}\n@ada")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"issue_number": "1", "url": "https://github.com/octo/repo/issues/1"}
	if diff := cmp.Diff(want, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	if _, err := createIssue(client, "Title only", ""); err != nil {
		t.Fatal(err)
	}
	sent := func(body string) request {
		return request{method: http.MethodPost, path: "/repos/octo/repo/issues", authorization: "Bearer access", body: body}
	}
	requests := []request{sent(`{"body":"See {{ this }}\n@ada","title":"Build failed  again"}`), sent(`{"title":"Title only"}`)}
	if diff := cmp.Diff(requests, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestCreateIssueWithoutTitleSendsNothing(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	for _, title := range []string{"", " \n\t"} {
		if _, err := createIssue(client, title, "body"); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", title, err)
		}
	}
	if len(f.received()) != 0 {
		t.Error("a request was sent")
	}
}

func TestCreateIssueAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := createIssue((&fake{status: http.StatusCreated, answer: "<html>"}).client(t), "Title", "")
	if err != nil || len(outputs) != 0 {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}
