package microsoft_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// request is what the fake server received.
type request struct {
	method, path, query, authorization, prefer, contentType, body string
}

// fake is Microsoft Graph. With a status it gives that answer to every request.
type fake struct {
	status int
	header map[string]string
	answer string

	mu       sync.Mutex
	inbox    []map[string]any
	calendar []map[string]any
	// forgotten is the answer to the links of a tracking that Microsoft Graph no
	// longer keeps, as a status and an error.
	forgotten      int
	forgottenError string
	// kept limits it to the first request with a link.
	kept bool
	// made holds the events created, by transaction; conflict refuses the next.
	made     map[string]string
	conflict bool
	// unlisted makes the calendar answer without a list.
	unlisted bool
	// link replaces the host of the links.
	link     string
	requests []request
}

// now is the time of the first call; at counts the seconds from it.
var now = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

func at(second int) time.Time { return now.Add(time.Duration(second) * time.Second) }

// receive adds an email to the inbox.
func (f *fake) receive(id string, second int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inbox = append(f.inbox, map[string]any{
		"id": id, "subject": "Subject\r\n" + id, "bodyPreview": "Hello\r\nAda", "webLink": "https://outlook.live.com/owa/?ItemID=" + id,
		"receivedDateTime": at(second).Format(time.RFC3339),
		"from":             map[string]any{"emailAddress": map[string]any{"name": "Grace\u202e", "address": "grace@example.com"}},
	})
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, authorization: r.Header.Get("Authorization"),
		prefer: r.Header.Get("Prefer"), contentType: r.Header.Get("Content-Type"), body: string(body),
	})
	for name, value := range f.header {
		w.Header().Set(name, value)
	}
	switch {
	case f.status != 0:
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.answer)
	case r.URL.Path == "/v1.0/me":
		_, _ = io.WriteString(w, `{"id":"42","mail":null,"userPrincipalName":"ada@example.com"}`)
	case r.URL.Path == "/v1.0/me/mailFolders/inbox/messages/delta":
		f.delta(w, r)
	case r.URL.Path == "/v1.0/me/sendMail" && r.Method == http.MethodPost:
		w.WriteHeader(http.StatusAccepted)
	case r.URL.Path == "/v1.0/me/events" && r.Method == http.MethodPost:
		f.create(w, body)
	case strings.HasPrefix(r.URL.Path, "/v1.0/me/drive/root:/") && r.Method == http.MethodPut:
		// The name was taken.
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"file","name":"Été 1 1.txt","webUrl":"https://onedrive.live.com/?id=file"}`)
	case r.URL.Path == "/v1.0/me/calendar/calendarView" && f.unlisted:
		_, _ = io.WriteString(w, `{}`)
	case r.URL.Path == "/v1.0/me/calendar/calendarView":
		f.calendarView(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// delta answers one page of the changes of the inbox. The token of a link holds
// where to go on and the date that the tracking starts at.
func (f *fake) delta(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from, after := 0, strings.TrimPrefix(query.Get("$filter"), "receivedDateTime gt ")
	if token := query.Get("$skiptoken") + query.Get("$deltatoken"); token != "" {
		if f.forgotten != 0 {
			w.WriteHeader(f.forgotten)
			_, _ = io.WriteString(w, `{"error":`+f.forgottenError+`}`)
			if f.kept {
				f.forgotten = 0
			}
			return
		}
		position, date, _ := strings.Cut(token, "_")
		from, _ = strconv.Atoi(position)
		after = date
	}
	since, err := time.Parse(time.RFC3339, after)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	items := []map[string]any{}
	for _, item := range f.inbox {
		// As Microsoft Graph does, the filter lets the removed emails through.
		received, isEmail := item["receivedDateTime"].(string)
		if date, _ := time.Parse(time.RFC3339, received); !isEmail || date.After(since) {
			items = append(items, item)
		}
	}
	size, _ := strconv.Atoi(r.Header.Get("Prefer")[strings.LastIndex(r.Header.Get("Prefer"), "=")+1:])
	to := min(from+size, len(items))
	host := "https://graph.microsoft.com"
	if f.link != "" {
		host = f.link
	}
	name, parameter := "@odata.deltaLink", "$deltatoken"
	if to < len(items) {
		name, parameter = "@odata.nextLink", "$skiptoken"
	}
	link := host + r.URL.Path + "?" + url.Values{parameter: {strconv.Itoa(to) + "_" + after}}.Encode()
	_ = json.NewEncoder(w).Encode(map[string]any{"value": items[from:to], name: link})
}

// plan adds an event to the calendar, from a minute to another; changes replace
// some of its properties.
func (f *fake) plan(id string, from, to int, changes map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	date := func(minute int) map[string]any {
		return map[string]any{"dateTime": at(minute*60).Format("2006-01-02T15:04:05") + ".0000000", "timeZone": "UTC"}
	}
	item := map[string]any{
		"id": id, "subject": "Meeting " + id, "start": date(from), "end": date(to), "isAllDay": false, "isCancelled": false,
		"location": map[string]any{"displayName": "Room 1"}, "webLink": "https://outlook.live.com/calendar/item/" + id,
	}
	maps.Copy(item, changes)
	f.calendar = append(f.calendar, item)
}

// create answers with one event for each transaction.
func (f *fake) create(w http.ResponseWriter, body []byte) {
	if f.conflict {
		w.WriteHeader(http.StatusConflict)
		return
	}
	var event struct {
		TransactionID string `json:"transactionId"`
	}
	if err := json.Unmarshal(body, &event); err != nil || event.TransactionID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id, known := f.made[event.TransactionID]
	if !known {
		if f.made == nil {
			f.made = map[string]string{}
		}
		id = "made-" + strconv.Itoa(len(f.made)+1)
		f.made[event.TransactionID] = id
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "webLink": "https://outlook.live.com/calendar/item/" + id})
}

// calendarView answers the events that overlap a period, two a page.
func (f *fake) calendarView(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from, err := time.Parse(time.RFC3339, query.Get("startDateTime"))
	to, toErr := time.Parse(time.RFC3339, query.Get("endDateTime"))
	if err != nil || toErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	date := func(item map[string]any, name string) time.Time {
		given, _ := item[name].(map[string]any)
		text, _ := given["dateTime"].(string)
		parsed, _ := time.Parse("2006-01-02T15:04:05", text)
		return parsed
	}
	items := []map[string]any{}
	for _, item := range f.calendar {
		if !date(item, "start").After(to) && !date(item, "end").Before(from) {
			items = append(items, item)
		}
	}
	skip, _ := strconv.Atoi(query.Get("$skip"))
	answer := map[string]any{"value": items[skip:min(skip+2, len(items))]}
	if skip+2 < len(items) {
		host := "https://graph.microsoft.com"
		if f.link != "" {
			host = f.link
		}
		query.Set("$skip", strconv.Itoa(skip+2))
		answer["@odata.nextLink"] = host + r.URL.Path + "?" + query.Encode()
	}
	_ = json.NewEncoder(w).Encode(answer)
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
