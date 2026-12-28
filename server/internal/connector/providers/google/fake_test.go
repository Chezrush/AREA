package google_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// request is what the fake server received.
type request struct {
	method, path, query, authorization, body string
}

// email is a message of the inbox; its history id is its position.
type email struct {
	id, from, subject string
}

// fake is Gmail and Google Calendar. With a status it gives that answer to every
// request.
type fake struct {
	status int
	header map[string]string
	answer string

	mu     sync.Mutex
	inbox  []email
	events map[string]string // by id, the body that created it
	// deleted holds the emails that the history names but that are gone.
	deleted []string
	// broken holds the emails that Gmail fails to give.
	broken []string
	// expired says that Gmail no longer keeps the history asked for.
	expired bool
	// cancelled says that the events already created were deleted since.
	cancelled bool
	requests  []request
}

// pageSize is the number of history records of one page.
const pageSize = 15

// historyStart is the history id of an empty mailbox.
const historyStart = 100

func (f *fake) receive(e ...email) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inbox = append(f.inbox, e...)
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery,
		authorization: r.Header.Get("Authorization"), body: string(body),
	})
	for name, value := range f.header {
		w.Header().Set(name, value)
	}
	const gmail, calendar = "/gmail/v1/users/me/", "/calendar/v3/calendars/primary/events"
	switch {
	case f.status != 0:
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.answer)
	case r.URL.Path == gmail+"profile":
		_ = json.NewEncoder(w).Encode(map[string]string{"emailAddress": "ada@example.com", "historyId": strconv.Itoa(historyStart + len(f.inbox))})
	case r.URL.Path == gmail+"history":
		if f.expired {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		from, _ := strconv.Atoi(r.URL.Query().Get("startHistoryId"))
		if token := r.URL.Query().Get("pageToken"); token != "" {
			from, _ = strconv.Atoi(token)
		}
		page := map[string]any{"historyId": strconv.Itoa(historyStart + len(f.inbox))}
		var records []map[string]any
		for i := from - historyStart; i < len(f.inbox); i++ {
			if len(records) == pageSize {
				page["nextPageToken"] = strconv.Itoa(historyStart + i)
				break
			}
			records = append(records, map[string]any{
				"id":            strconv.Itoa(historyStart + i + 1),
				"messagesAdded": []any{map[string]any{"message": map[string]any{"id": f.inbox[i].id}}},
			})
		}
		page["history"] = records
		_ = json.NewEncoder(w).Encode(page)
	case strings.HasPrefix(r.URL.Path, gmail+"messages/"):
		id := strings.TrimPrefix(r.URL.Path, gmail+"messages/")
		if slices.Contains(f.broken, id) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		i := slices.IndexFunc(f.inbox, func(e email) bool { return e.id == id })
		if i < 0 || slices.Contains(f.deleted, id) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": id, "internalDate": "1797242400000",
			"payload": map[string]any{"headers": []map[string]string{
				{"name": "From", "value": f.inbox[i].from}, {"name": "Subject", "value": f.inbox[i].subject},
			}},
		})
	case r.URL.Path == calendar && r.Method == http.MethodPost:
		var created struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(body, &created)
		if _, taken := f.events[created.ID]; taken {
			w.WriteHeader(http.StatusConflict)
			return
		}
		if f.events == nil {
			f.events = map[string]string{}
		}
		f.events[created.ID] = string(body)
		_, _ = io.WriteString(w, `{"htmlLink":"https://calendar.google.com/event?eid=1"}`)
	case strings.HasPrefix(r.URL.Path, calendar+"/") && f.cancelled:
		_, _ = io.WriteString(w, `{"status":"cancelled","htmlLink":"https://calendar.google.com/event?eid=1"}`)
	case strings.HasPrefix(r.URL.Path, calendar+"/"):
		_, _ = io.WriteString(w, `{"htmlLink":"https://calendar.google.com/event?eid=1"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// client returns a client that reaches the fake server, whatever host is asked.
func (f *fake) client(t *testing.T) *http.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Transport: redirected{to: target, next: server.Client().Transport}}
}

func (f *fake) received() []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

type redirected struct {
	to   *url.URL
	next http.RoundTripper
}

func (r redirected) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = r.to.Scheme, r.to.Host
	return r.next.RoundTrip(clone)
}
