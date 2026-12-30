package microsoft_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func saveFile(client *http.Client, folder, name string) (map[string]any, error) {
	return microsoft.SaveFile(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Now: now,
		Params: map[string]any{"folder": folder, "name": name, "content": "Première ligne\nSecond line"},
	}, "key")
}

func TestSaveFile(t *testing.T) {
	f := &fake{}
	outputs, err := saveFile(f.client(t), "AREA/My notes", "Été 1.txt")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"file_id": "file", "name": "Été 1 1.txt", "url": "https://onedrive.live.com/?id=file"}, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	want := []request{{
		method: http.MethodPut, path: "/v1.0/me/drive/root:/AREA/My%20notes/%C3%89t%C3%A9%201.txt:/content",
		query: "@microsoft.graph.conflictBehavior=rename", authorization: "Bearer secret-token",
		contentType: "text/plain", body: "Première ligne\nSecond line",
	}}
	if diff := cmp.Diff(want, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestSaveFileStaysInTheFolder(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	for _, test := range [][2]string{
		{"..", "a.txt"},
		{"AREA/../Private", "a.txt"},
		{"AREA/.", "a.txt"},
		{"/AREA", "a.txt"},
		{"AREA//Notes", "a.txt"},
		{"AREA:", "a.txt"},
		{"AREA%2F..", "a.txt"},
		{"", "a.txt"},
		{"AREA", ".."},
		{"AREA", "../a.txt"},
		{"AREA", `..\a.txt`},
		{"AREA", "a.txt:/content"},
		{"AREA", "a\n.txt"},
		{"AREA", "a."},
		{"AREA", ""},
	} {
		if _, err := saveFile(client, test[0], test[1]); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", test, err)
		}
	}
	if got := f.received(); len(got) != 0 {
		t.Errorf("requests = %+v", got)
	}
}

func TestSaveFileInAFullDrive(t *testing.T) {
	_, err := saveFile((&fake{status: http.StatusInsufficientStorage}).client(t), "AREA", "a.txt")
	if e := apperr.From(err); e.Code != apperr.ProviderRejected || !strings.Contains(e.Message, "full") {
		t.Errorf("error = %v", err)
	}
}

// Failing the step would save the file a second time.
func TestSaveFileWithAnUnreadableAnswer(t *testing.T) {
	outputs, err := saveFile(answers(strings.NewReader("<html>")), "AREA", "a.txt")
	if err != nil || len(outputs) != 0 {
		t.Errorf("SaveFile() = %v, %v", outputs, err)
	}
}
