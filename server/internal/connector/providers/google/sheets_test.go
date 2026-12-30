package google_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const spreadsheet = "1AbC_dEf-GhIjKlMnOpQrStUvWxYz01234"

// appendRow stores the values as Google does: a text that starts with = becomes a
// formula, and one that looks like a number a number, only when it is asked to
// interpret them.
func (f *fake) appendRow(w http.ResponseWriter, r *http.Request, body []byte) {
	refuse := func(status int, reason string) {
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, `{"error":{"code":%d,"message":"refused","status":%q}}`, status, reason)
	}
	path, ok := strings.CutPrefix(r.URL.EscapedPath(), "/v4/spreadsheets/"+spreadsheet+"/values/")
	if !ok {
		refuse(http.StatusNotFound, "NOT_FOUND")
		return
	}
	area, verb, _ := strings.Cut(path, ":")
	name, err := url.PathUnescape(area)
	name, quoted := strings.CutPrefix(name, "'")
	name, closed := strings.CutSuffix(name, "'")
	sheet := strings.ReplaceAll(name, "''", "'")
	// A quote of the name is written twice; alone, it ends the name.
	closed = closed && strings.Count(strings.ReplaceAll(name, "''", ""), "'") == 0
	rows, known := f.sheets[sheet]
	option := r.URL.Query().Get("valueInputOption")
	var given struct {
		Values [][]string `json:"values"`
	}
	if err != nil || verb != "append" || !quoted || !closed || !known || json.Unmarshal(body, &given) != nil || len(given.Values) != 1 ||
		option != "RAW" && option != "USER_ENTERED" || r.URL.Query().Get("insertDataOption") != "INSERT_ROWS" {
		refuse(http.StatusBadRequest, "INVALID_ARGUMENT")
		return
	}
	var row []string
	for _, value := range given.Values[0] {
		kind := "text"
		if option == "USER_ENTERED" && strings.HasPrefix(value, "=") {
			kind = "formula"
		}
		row = append(row, kind+" "+value)
	}
	f.sheets[sheet] = append(rows, row)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"spreadsheetId": spreadsheet, "updates": map[string]any{"updatedRange": fmt.Sprintf("%s!A%d", sheet, len(rows)+1), "updatedRows": 1},
	})
}

// addRow appends to a spreadsheet; params complete or replace the others.
func addRow(client *http.Client, params map[string]any) (map[string]any, error) {
	all := map[string]any{"spreadsheet": spreadsheet, "sheet": "Runs", "value_1": "one"}
	maps.Copy(all, params)
	return google.AppendRow(context.Background(), catalog.Call{Client: client, AccessToken: "secret-token", Params: all}, "key")
}

func TestAppendRow(t *testing.T) {
	f := &fake{scopes: []string{"spreadsheets"}, sheets: map[string][][]string{"Runs": {{"text header"}}}}
	client := f.client(t)
	outputs, err := addRow(client, map[string]any{"value_1": "2026-12-14", "value_3": "line\nbreak", "value_4": ""})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"range": "Runs!A2"}, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([][]string{{"text header"}, {"text 2026-12-14", "text ", "text line\nbreak"}}, f.sheets["Runs"]); diff != "" {
		t.Errorf("rows (-want +got):\n%s", diff)
	}
	if got := f.received()[0]; got.method != http.MethodPost || got.authorization != "Bearer secret-token" {
		t.Errorf("request = %+v", got)
	}
}

func TestAppendRowStoresAFormulaAsText(t *testing.T) {
	f := &fake{sheets: map[string][][]string{"Runs": nil}}
	client := f.client(t)
	values := map[string]any{"value_1": `=IMPORTXML("https://example.com";"//a")`, "value_2": "+1", "value_3": "-1", "value_4": "@a", "value_8": "=1"}
	if _, err := addRow(client, values); err != nil {
		t.Fatal(err)
	}
	want := []string{`text =IMPORTXML("https://example.com";"//a")`, "text +1", "text -1", "text @a", "text ", "text ", "text ", "text =1"}
	if diff := cmp.Diff(want, f.sheets["Runs"][0]); diff != "" {
		t.Errorf("row (-want +got):\n%s", diff)
	}
	for _, interpret := range []bool{false, true} {
		if _, err := addRow(client, map[string]any{"value_1": "=1+1", "interpret_values": interpret}); err != nil {
			t.Fatal(err)
		}
	}
	if diff := cmp.Diff([][]string{{"text =1+1"}, {"formula =1+1"}}, f.sheets["Runs"][1:]); diff != "" {
		t.Errorf("rows (-want +got):\n%s", diff)
	}
}

func TestAppendRowFindsAnySheetName(t *testing.T) {
	f := &fake{sheets: map[string][][]string{}}
	client := f.client(t)
	for _, name := range []string{"A1", "Été 2026/27", "Ada's", "a:clear", "50% ?#", "'"} {
		f.sheets[name] = nil
		if _, err := addRow(client, map[string]any{"sheet": name}); err != nil || len(f.sheets[name]) != 1 {
			t.Errorf("%q: rows = %v, error = %v", name, f.sheets[name], err)
		}
	}
}

func TestAppendRowRefusals(t *testing.T) {
	f := &fake{sheets: map[string][][]string{"Runs": nil}}
	client := f.client(t)
	_, err := addRow(client, map[string]any{"sheet": "Other"})
	var reason catalog.ReasonError
	if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, "no sheet of this name") ||
		!errors.As(err, &reason) || reason != "INVALID_ARGUMENT" {
		t.Errorf("missing sheet: error = %v, reason %q", err, reason)
	}
	_, err = addRow(client, map[string]any{"spreadsheet": "1234567890"})
	if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, "does not find") {
		t.Errorf("missing spreadsheet: error = %v", err)
	}
	sent := len(f.received())
	for name, params := range map[string]map[string]any{
		"no value": {"value_1": "", "value_2": ""}, "no sheet": {"sheet": ""},
		"path": {"spreadsheet": "../../v4/x"}, "address": {"spreadsheet": "https://docs.google.com/spreadsheets/d/1"},
	} {
		if _, err := addRow(client, params); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	if len(f.received()) != sent || len(f.sheets["Runs"]) != 0 {
		t.Error("a request was sent for invalid parameters")
	}
}

func TestAppendRowAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := addRow((&fake{status: http.StatusOK, answer: "<html>"}).client(t), nil)
	if err != nil || len(outputs) != 0 {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}

// Google limits the requests per minute without saying for how long.
func TestAppendRowWaitsWhenGoogleLimits(t *testing.T) {
	f := &fake{status: http.StatusTooManyRequests, answer: `{"error":{"status":"RESOURCE_EXHAUSTED"}}`}
	_, err := addRow(f.client(t), nil)
	if limited, ok := errors.AsType[catalog.RateLimitedError](err); !ok || limited.RetryAfter <= 0 {
		t.Errorf("error = %v", err)
	}
}
