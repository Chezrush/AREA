package portable_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/templates"
)

type fakeListings map[string]portable.Listing

func (f fakeListings) Listings(context.Context) (map[string]portable.Listing, error) { return f, nil }

func store(t *testing.T, listings fakeListings) *portable.Templates {
	t.Helper()
	official, err := portable.NewTemplates(templates.FS, portable.New(nil, nil), listings)
	if err != nil {
		t.Fatal(err)
	}
	return official
}

func slugs(t *testing.T, from *portable.Templates, search portable.Search) []string {
	t.Helper()
	page, err := from.List(t.Context(), search)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, c := range page.Cards {
		found = append(found, c.Slug)
	}
	return found
}

func TestSearch(t *testing.T) {
	official := store(t, nil)
	// Without its accent, the French "liké" is also the English "like" of another template.
	for name, tc := range map[string]struct {
		search portable.Search
		want   []string
	}{
		"english name":             {portable.Search{Text: "SHARE your"}, []string{"share-your-sound"}},
		"french name":              {portable.Search{Text: "partage ton"}, []string{"share-your-sound"}},
		"french summary, accents":  {portable.Search{Text: " LIKÉ "}, []string{"liked-to-playlist", "share-your-sound"}},
		"without its accent":       {portable.Search{Text: "like"}, []string{"liked-to-playlist", "share-your-sound"}},
		"accent in two characters": {portable.Search{Text: "like\u0301"}, []string{"liked-to-playlist", "share-your-sound"}},
		"straight apostrophe":      {portable.Search{Text: "BLOQUE L'HEURE"}, []string{"book-the-hour"}},
		"curly apostrophe":         {portable.Search{Text: "bloque l’heure"}, []string{"book-the-hour"}},
		"category":                 {portable.Search{Category: "music"}, []string{"liked-to-playlist", "share-your-sound", "your-anthem"}},
		"service and category":     {portable.Search{Category: "music", ServiceID: "discord"}, []string{"share-your-sound", "your-anthem"}},
		"service, featured before": {portable.Search{Category: "dev", ServiceID: "discord"}, []string{"tell-everyone", "no-bug-unnoticed"}},
		"nothing":                  {portable.Search{Text: "carburateur"}, nil},
	} {
		if got := slugs(t, official, tc.search); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestPagesHoldEachTemplateOnce(t *testing.T) {
	official := store(t, fakeListings{"your-anthem": {Published: true, Featured: true}})
	all := slugs(t, official, portable.Search{})
	if len(all) != 9 || !slices.Equal(all[:2], []string{"tell-everyone", "your-anthem"}) {
		t.Fatalf("list = %v, want the featured ones first", all)
	}
	var paged []string
	search := portable.Search{Limit: 4}
	for {
		page, err := official.List(t.Context(), search)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 9 || len(page.Cards) > 4 {
			t.Fatalf("page of %d, total %d", len(page.Cards), page.Total)
		}
		for _, c := range page.Cards {
			paged = append(paged, c.Slug)
		}
		if page.Next == "" {
			break
		}
		search.Cursor = page.Next
	}
	if !slices.Equal(paged, all) {
		t.Errorf("pages = %v, want %v", paged, all)
	}
	for _, refused := range []portable.Search{{Cursor: "!"}, {Limit: -1}, {Limit: 101}} {
		if _, err := official.List(t.Context(), refused); !isCode(err, apperr.RequestInvalid) {
			t.Errorf("%+v: error = %v", refused, err)
		}
	}
}

func TestAnUnpublishedTemplateIsNotFound(t *testing.T) {
	official := store(t, fakeListings{"no-bug-unnoticed": {Published: false, Featured: true}, "gone": {Published: true}})
	if found := slugs(t, official, portable.Search{}); len(found) != 8 || slices.Contains(found, "no-bug-unnoticed") || slices.Contains(found, "gone") {
		t.Errorf("list = %v", found)
	}
	for _, slug := range []string{"no-bug-unnoticed", "gone", "unknown"} {
		if _, err := official.Get(t.Context(), slug); !isCode(err, apperr.StoreNotFound) {
			t.Errorf("%s: error = %v, want store.not_found", slug, err)
		}
	}
}

func isCode(err error, code apperr.Code) bool {
	e, ok := errors.AsType[*apperr.Error](err)
	return ok && e.Code == code
}

// workflow does not start with a template that a client could not show.
func TestAMalformedTemplateIsRefused(t *testing.T) {
	const name = "tell-everyone.json"
	valid, err := templates.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	for problem, change := range map[string][2]string{
		"unknown field":                  {`"version": 1`, `"version": 1, "owner": "eve"`},
		"no version":                     {`"version": 1`, `"version": 0`},
		"not a day":                      {`"updatedAt": "2026-`, `"updatedAt": "26-`},
		"unknown color":                  {`"curacao"`, `"blue"`},
		"category":                       {`"dev"`, `"Dev"`},
		"missing language":               {`"Tell everyone"`, `""`},
		"long name":                      {`"Tell everyone"`, `"` + strings.Repeat("a", 101) + `"`},
		"step without a title":           {`"announce": {"en"`, `"other": {"en"`},
		"setting of a missing node":      {`"nodeId": "announce"`, `"nodeId": "ghost"`},
		"neither suggestion nor example": {`"example": "octocat/hello-world"`, `"example": ""`},
	} {
		changed := strings.Replace(string(valid), change[0], change[1], 1)
		if changed == string(valid) {
			t.Fatalf("%s: the file does not hold %s", problem, change[0])
		}
		files := fstest.MapFS{name: {Data: []byte(changed)}}
		if _, err := portable.NewTemplates(files, nil, nil); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: error = %v, want one that names the file", problem, err)
		}
	}
	if _, err := portable.NewTemplates(fstest.MapFS{"Tell_Everyone.json": {Data: valid}}, nil, nil); err == nil {
		t.Error("a file whose name is no slug was accepted")
	}
}
