package google

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	driveURL   = "https://www.googleapis.com/drive/v3/files"
	folderType = "application/vnd.google-apps.folder"
	// watchedFiles is how many files of a folder one poll looks at, the last
	// created first. Google may give them in several pages.
	watchedFiles  = 500
	maxDrivePages = 5
	// maxSeenFiles bounds the cursor, above what a poll can list.
	maxSeenFiles = 1000
)

// folderPattern is that of the manifest: the id goes into a search query.
var folderPattern = regexp.MustCompile(`^(root|[A-Za-z0-9_\-]{10,128})$`)

// folderCursor is where the watch of a folder stands.
type folderCursor struct {
	Seen []string `json:"seen"`
	// Floor is the creation of the oldest file looked at, when the folder holds
	// more of them: a file created before that comes up because others left.
	Floor time.Time `json:"floor,omitzero"`
}

type driveFile struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MIMEType    string    `json:"mimeType"`
	CreatedTime time.Time `json:"createdTime"`
	WebViewLink string    `json:"webViewLink"`
}

// NewFile returns the files that appeared in a folder since the cursor, created
// there or moved there. Without a readable cursor it only notes the current ones.
func NewFile(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	folder, _ := call.Params["folder"].(string)
	if !folderPattern.MatchString(folder) {
		return catalog.Batch{}, apperr.New(apperr.WorkflowInvalidParam, "This is not the id of a folder of Google Drive.")
	}
	var last folderCursor
	baseline := json.Unmarshal(raw, &last) != nil || last.Seen == nil
	if err := checkFolder(ctx, call, folder); err != nil {
		return catalog.Batch{}, err
	}
	files, truncated, err := listFolder(ctx, call, folder)
	if err != nil {
		return catalog.Batch{}, err
	}

	next := folderCursor{Seen: []string{}}
	if truncated && len(files) > 0 {
		next.Floor = files[0].CreatedTime
	}
	var batch catalog.Batch
	for _, file := range files {
		next.Seen = append(next.Seen, file.ID)
		if !baseline && !slices.Contains(last.Seen, file.ID) && file.CreatedTime.After(last.Floor) {
			batch.Events = append(batch.Events, file.event(folder, call.Now))
		}
	}
	// A file that leaves the folder and comes back is not new.
	for _, id := range last.Seen {
		if len(next.Seen) < maxSeenFiles && !slices.Contains(next.Seen, id) {
			next.Seen = append(next.Seen, id)
		}
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("google: encode the cursor: %w", err)
	}
	return batch, nil
}

// checkFolder makes sure that the folder is there: the list of a folder that is
// gone is empty, and not an error.
func checkFolder(ctx context.Context, call catalog.Call, folder string) error {
	var found struct {
		ID       string `json:"id"`
		MIMEType string `json:"mimeType"`
		Trashed  bool   `json:"trashed"`
	}
	if _, err := send(ctx, call, http.MethodGet, driveURL+"/"+folder+"?fields=id,mimeType,trashed", nil, &found); err != nil {
		return err
	}
	switch {
	case found.ID == "":
		return unreadable(catalog.ErrUnreadable)
	case found.MIMEType != folderType:
		return apperr.New(apperr.ProviderRejected, "This id of Google Drive is not the one of a folder.")
	case found.Trashed:
		return apperr.New(apperr.ProviderRejected, "The folder is in the trash of Google Drive.")
	}
	return nil
}

// listFolder returns the last files created among those of a folder, the oldest
// first, and whether the folder holds more of them.
func listFolder(ctx context.Context, call catalog.Call, folder string) ([]driveFile, bool, error) {
	query := url.Values{
		"q":        {"'" + folder + "' in parents and trashed = false and mimeType != '" + folderType + "'"},
		"orderBy":  {"createdTime desc"},
		"pageSize": {strconv.Itoa(watchedFiles)},
		"fields":   {"kind,incompleteSearch,nextPageToken,files(id,name,mimeType,createdTime,webViewLink)"},
	}
	var files []driveFile
	more := true
	for page := 0; more && page < maxDrivePages && len(files) < watchedFiles; page++ {
		var answer struct {
			Kind          string      `json:"kind"`
			Incomplete    bool        `json:"incompleteSearch"`
			NextPageToken string      `json:"nextPageToken"`
			Files         []driveFile `json:"files"`
		}
		if _, err := send(ctx, call, http.MethodGet, driveURL+"?"+query.Encode(), nil, &answer); err != nil {
			return nil, false, err
		}
		if answer.Kind != "drive#fileList" || answer.Incomplete {
			return nil, false, unreadable(catalog.ErrUnreadable)
		}
		files = append(files, answer.Files...)
		more = answer.NextPageToken != ""
		query.Set("pageToken", answer.NextPageToken)
	}
	slices.SortFunc(files, func(a, b driveFile) int {
		return cmp.Or(a.CreatedTime.Compare(b.CreatedTime), cmp.Compare(a.ID, b.ID))
	})
	// A file that arrives between two pages pushes another one on both.
	return slices.CompactFunc(files, func(a, b driveFile) bool { return a.ID == b.ID }), more, nil
}

// event publishes a file, which appeared at the latest now: Google does not say
// when a file was moved to a folder.
func (f driveFile) event(folder string, now time.Time) catalog.Event {
	outputs := map[string]any{
		"file_id":    f.ID,
		"name":       singleLine(f.Name),
		"type":       f.MIMEType,
		"created_at": f.CreatedTime.UTC().Format(time.RFC3339),
	}
	if f.WebViewLink != "" {
		outputs["url"] = f.WebViewLink
	}
	return catalog.Event{ExternalID: folder + "/" + f.ID, OccurredAt: now, Outputs: outputs}
}
