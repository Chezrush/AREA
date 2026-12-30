package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	sheetsURL = "https://sheets.googleapis.com/v4/spreadsheets/"
	// columns is how many value parameters the manifest declares.
	columns = 8
)

// spreadsheetPattern is that of the manifest: the id goes into a path.
var spreadsheetPattern = regexp.MustCompile(`^[A-Za-z0-9_\-]{10,128}$`)

// AppendRow adds a row after the last table of a sheet. It takes no idempotency
// key: Google Sheets has none for a row. The values are stored as text, so none
// becomes a formula, unless the user asks Google to interpret them.
func AppendRow(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	spreadsheet, _ := call.Params["spreadsheet"].(string)
	sheet, _ := call.Params["sheet"].(string)
	if !spreadsheetPattern.MatchString(spreadsheet) || sheet == "" {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A row needs the id of a spreadsheet and the name of a sheet.")
	}
	var row, cells []string
	for column := 1; column <= columns; column++ {
		value, _ := call.Params["value_"+strconv.Itoa(column)].(string)
		cells = append(cells, value)
		// A cell without a value stays empty. The row starts at the first column that
		// the table uses: the docs ask for a header.
		if value != "" {
			row = cells
		}
	}
	if len(row) == 0 {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "Every value of the row is empty.")
	}
	option := "RAW"
	if interpret, _ := call.Params["interpret_values"].(bool); interpret {
		option = "USER_ENTERED"
	}
	payload, err := json.Marshal(map[string][][]string{"values": {row}})
	if err != nil {
		return nil, fmt.Errorf("google: encode the row: %w", err)
	}

	var appended struct {
		Updates struct {
			Range string `json:"updatedRange"`
		} `json:"updates"`
	}
	address := sheetsURL + spreadsheet + "/values/" + wholeSheet(sheet) + ":append?insertDataOption=INSERT_ROWS&valueInputOption=" + option
	status, err := send(ctx, call, http.MethodPost, address, payload, &appended)
	if refused, ok := errors.AsType[catalog.StatusError](err); ok && refused == http.StatusBadRequest {
		return nil, apperr.Wrap(apperr.ProviderRejected, err,
			"Google refuses the row: the spreadsheet has no sheet of this name, or the file is not a Google Sheet.")
	}
	// The row is there once Google accepts it: an unreadable answer must not fail
	// the step, which could then add it again.
	if err != nil && (status < 200 || status >= 300) {
		return nil, err
	}
	outputs := map[string]any{}
	if appended.Updates.Range != "" {
		outputs["range"] = appended.Updates.Range
	}
	return outputs, nil
}

// wholeSheet names every cell of a sheet, as a segment of a path. The quotes keep
// a name such as A1 from being read as a cell, and a colon would end the range.
func wholeSheet(name string) string {
	quoted := "'" + strings.ReplaceAll(name, "'", "''") + "'"
	return strings.ReplaceAll(url.PathEscape(quoted), ":", "%3A")
}
