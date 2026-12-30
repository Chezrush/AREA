package google_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	watchedFolder = "folder-1234567890"
	otherFolder   = "folder-0987654321"
	folderMIME    = "application/vnd.google-apps.folder"
)

// stored is a file or a folder of Google Drive.
type stored struct {
	id, parent, mimeType string
	minute               int
	trashed              bool
}

// store adds plain files to a folder, created at a minute.
func (f *fake) store(folder string, minute int, ids ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range ids {
		f.drive = append(f.drive, stored{id: id, parent: folder, mimeType: "text/plain", minute: minute})
	}
}

// change edits the file of an id.
func (f *fake) change(id string, edit func(*stored)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	edit(&f.drive[slices.IndexFunc(f.drive, func(s stored) bool { return s.id == id })])
}

// files answers the reading of one file, and the only search that is expected.
func (f *fake) files(w http.ResponseWriter, r *http.Request) {
	if id, ok := strings.CutPrefix(r.URL.Path, "/drive/v3/files/"); ok {
		for _, file := range f.drive {
			if file.id == id {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "mimeType": file.mimeType, "trashed": file.trashed})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":404,"errors":[{"domain":"global","reason":"notFound"}]}}`))
		return
	}
	query := r.URL.Query()
	parent, ok := strings.CutSuffix(query.Get("q"), "' in parents and trashed = false and mimeType != '"+folderMIME+"'")
	size, err := strconv.Atoi(query.Get("pageSize"))
	if !ok || err != nil || size < 1 || query.Get("orderBy") != "createdTime desc" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var found []stored
	for _, file := range f.drive {
		if "'"+file.parent == parent && !file.trashed && file.mimeType != folderMIME {
			found = append(found, file)
		}
	}
	slices.SortStableFunc(found, func(a, b stored) int { return b.minute - a.minute })
	if f.pageSize != 0 {
		size = f.pageSize
	}
	start, _ := strconv.Atoi(query.Get("pageToken"))
	end := min(start+size, len(found))
	list := []map[string]any{}
	for _, file := range found[start:end] {
		list = append(list, map[string]any{
			"id": file.id, "name": "Name\nof " + file.id, "mimeType": file.mimeType,
			"createdTime": at(file.minute).Format("2006-01-02T15:04:05.000Z"), "webViewLink": "https://drive.google.com/file/d/" + file.id + "/view",
		})
	}
	answer := map[string]any{"kind": "drive#fileList", "incompleteSearch": false, "files": list}
	if end < len(found) {
		answer["nextPageToken"] = strconv.Itoa(end)
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// folderPoller watches the folder of a fake that holds two empty folders.
func folderPoller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	f.drive = append(f.drive, stored{id: watchedFolder, parent: "root", mimeType: folderMIME}, stored{id: otherFolder, parent: watchedFolder, mimeType: folderMIME})
	call := catalog.Call{Client: f.client(t), AccessToken: "access", Now: at(0), Params: map[string]any{"folder": watchedFolder}}
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := google.NewFile(context.Background(), call, cursor)
		if err != nil {
			t.Fatal(err)
		}
		return batch
	}
}

func names(batch catalog.Batch) string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, fmt.Sprint(event.Outputs["file_id"]))
	}
	return strings.Join(got, " ")
}

func TestNewFile(t *testing.T) {
	f := &fake{}
	poll := folderPoller(t, f)
	f.store(watchedFolder, 1, "old")
	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %s", names(first))
	}
	f.store(watchedFolder, 2, "new")
	f.store(otherFolder, 2, "elsewhere")
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: watchedFolder + "/new",
		OccurredAt: at(0),
		Outputs: map[string]any{
			"file_id": "new", "name": "Name of new", "type": "text/plain", "created_at": at(2).Format(time.RFC3339),
			"url": "https://drive.google.com/file/d/new/view",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("a file is returned twice: %s", names(again))
	}
}

func TestNewFileOfAnEmptyFolder(t *testing.T) {
	f := &fake{}
	poll := folderPoller(t, f)
	cursor := poll(nil).Cursor
	f.store(watchedFolder, 1, "b", "a")
	if got := names(poll(cursor)); got != "a b" {
		t.Errorf("files = %q", got)
	}
}

func TestNewFileMovedToTheFolder(t *testing.T) {
	f := &fake{}
	poll := folderPoller(t, f)
	f.store(watchedFolder, 5, "here")
	f.store(otherFolder, 1, "older")
	cursor := poll(nil).Cursor
	f.change("older", func(s *stored) { s.parent = watchedFolder })
	batch := poll(cursor)
	if got := names(batch); got != "older" {
		t.Errorf("files = %q", got)
	}
	// It leaves and comes back.
	f.change("here", func(s *stored) { s.trashed = true })
	batch = poll(batch.Cursor)
	f.change("here", func(s *stored) { s.trashed = false })
	if got := names(poll(batch.Cursor)); got != "" {
		t.Errorf("files that came back = %q", got)
	}
}

func TestNewFileOfALargeFolder(t *testing.T) {
	f := &fake{pageSize: 200}
	poll := folderPoller(t, f)
	for i := range 700 {
		f.store(watchedFolder, i, fmt.Sprintf("file-%03d", i))
	}
	first := poll(nil)
	if got := len(f.received()); got != 4 {
		t.Errorf("%d requests, want the folder and three pages", got)
	}
	// Files leave: older ones, never seen, come up.
	for _, id := range []string{"file-600", "file-650", "file-699"} {
		f.change(id, func(s *stored) { s.trashed = true })
	}
	f.store(watchedFolder, 701, "new")
	next := poll(first.Cursor)
	if got := names(next); got != "new" {
		t.Errorf("files = %q", got)
	}
	f.store(watchedFolder, 702, "newer")
	if got := names(poll(next.Cursor)); got != "newer" {
		t.Errorf("files = %q", got)
	}
}

func TestNewFileRefusals(t *testing.T) {
	f := &fake{}
	folderPoller(t, f)
	f.store(watchedFolder, 1, "plain-file-1")
	f.drive = append(f.drive, stored{id: "trashed-folder", mimeType: folderMIME, trashed: true})
	client := f.client(t)
	for folder, message := range map[string]string{
		"plain-file-1":   "not the one of a folder",
		"trashed-folder": "in the trash",
		"missing-folder": "does not find",
	} {
		_, err := google.NewFile(context.Background(), catalog.Call{Client: client, Params: map[string]any{"folder": folder}}, nil)
		if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, message) {
			t.Errorf("%s: error = %v", folder, err)
		}
	}
	sent := len(f.received())
	for _, folder := range []string{"", "short", "a' or 'b' in parents", "https://drive.google.com/drive/folders/1234567890"} {
		_, err := google.NewFile(context.Background(), catalog.Call{Client: client, Params: map[string]any{"folder": folder}}, nil)
		if apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", folder, err)
		}
	}
	if len(f.received()) != sent {
		t.Error("a request was sent for an invalid folder")
	}
}

// A list that is not whole must not become what the next poll is compared with.
func TestNewFileDoesNotTrustAnIncompleteAnswer(t *testing.T) {
	folder := `{"id":"x","mimeType":"` + folderMIME + `",`
	for name, answer := range map[string]string{
		"no folder":  `{}`,
		"not a list": folder + `"files":[]}`,
		"incomplete": folder + `"kind":"drive#fileList","incompleteSearch":true,"files":[]}`,
		"no date":    folder + `"kind":"drive#fileList","files":[{"id":"a","createdTime":"yesterday"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{status: http.StatusOK, answer: answer}
			_, err := google.NewFile(context.Background(), catalog.Call{Client: f.client(t), Params: map[string]any{"folder": watchedFolder}}, nil)
			if apperr.From(err).Code != apperr.ProviderUnavailable {
				t.Errorf("error = %v", err)
			}
		})
	}
}
