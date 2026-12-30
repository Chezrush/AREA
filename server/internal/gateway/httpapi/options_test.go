package httpapi_test

import (
	"net/http"
	"testing"

	"google.golang.org/protobuf/proto"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

func TestListServiceOptions(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodGet, "/v1/services/github/options?source=github.labels&parent=octo%2Frepo&q=bug&limit=5&cursor=c", "", true)
	if want := `{"items":[{"label":"repo","value":"octo/repo"}],"nextCursor":"next"}` + "\n"; res.status != http.StatusOK || string(res.body) != want {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	want := &connectorv1.ListOptionsRequest{ProviderId: "github", Source: "github.labels", Parent: "octo/repo", Query: "bug", Limit: 5, Cursor: "c"}
	if !proto.Equal(connections.options, want) || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.options, connections.user)
	}
}

func TestListServiceOptionsWithoutASource(t *testing.T) {
	connections := &fakeConnections{}
	for _, path := range []string{"/v1/services/github/options", "/v1/services/Git-Hub/options?source=x.y", "/v1/services/github/options?source=x.y&limit=101"} {
		assertProblem(t, connectionsCall(t, connections, http.MethodGet, path, "", true), http.StatusBadRequest, "request.invalid")
	}
	if connections.options != nil {
		t.Errorf("asked %v", connections.options)
	}
}
