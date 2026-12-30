package microsoft

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// namePattern is the one of the manifest for the name of a file or a folder. It
// starts with no dot, so that no part of a path leaves the folder.
var namePattern = regexp.MustCompile(`^[^\x00-\x1f"*:<>?/\\|#%.~ ]([^\x00-\x1f"*:<>?/\\|#%]*[^\x00-\x1f"*:<>?/\\|#%. ])?$`)

// SaveFile saves a text as a new file in a folder of the OneDrive of the user.
// When the name is taken OneDrive gives another one, so nothing is overwritten:
// a repeated call leaves a second file.
func SaveFile(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	folder, _ := call.Params["folder"].(string)
	name, _ := call.Params["name"].(string)
	content, _ := call.Params["content"].(string)
	var path strings.Builder
	for _, part := range append(strings.Split(folder, "/"), name) {
		if !namePattern.MatchString(part) {
			return nil, apperr.New(apperr.WorkflowInvalidParam, "This name of a file or a folder is not allowed.")
		}
		path.WriteString("/" + url.PathEscape(part))
	}
	var file struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		WebURL string `json:"webUrl"`
	}
	address := graphURL + "/me/drive/root:" + path.String() + ":/content?@microsoft.graph.conflictBehavior=rename"
	status, err := send(ctx, call, http.MethodPut, address, "text/plain", []byte(content), &file)
	if status == http.StatusInsufficientStorage {
		return nil, apperr.Wrap(apperr.ProviderRejected, err, "The OneDrive of this account is full.")
	}
	// The file exists once OneDrive accepts it: an unreadable answer must not make
	// the step save it again.
	if err != nil && (status < 200 || status >= 300) {
		return nil, err
	}
	outputs := map[string]any{}
	for key, value := range map[string]string{"file_id": file.ID, "name": file.Name, "url": file.WebURL} {
		if value != "" {
			outputs[key] = value
		}
	}
	return outputs, nil
}
