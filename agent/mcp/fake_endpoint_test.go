package mcp

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

type fakeEndpoint struct {
	mutex          sync.Mutex
	isStateless    bool
	session        int
	calls          []http.Header
	deleted        []string
	replies        chan string
	cancelled      atomic.Int64
	hangStarted    chan struct{}
	initialSession string
}

const fakeHTTPTools = `{"tools":[{"name":"json"},{"name":"events"},{"name":"cut"},{"name":"hang"},{"name":"hang-once"},{"name":"beat"},{"name":"broken"},{"name":"wrong-id"},
	{"name":"région","inputSchema":{"properties":{"where":{"properties":{"zone":{"x-mcp-header":"Zone"}}},"n":{"x-mcp-header":"N"},"no":{"x-mcp-header":"No"}}}}]}`

func startEndpoint(t *testing.T, fake *fakeEndpoint) *Servers {
	t.Helper()
	fake.replies = make(chan string, 1)
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	opened := open(t, fmt.Sprintf(`"web":{"type":"http","url":%q,"headers":{"Authorization":"Bearer key"},"timeout":300}`, server.URL))
	wantNoProblem(t, opened)
	return opened
}

func (f *fakeEndpoint) currentSession() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return fmt.Sprintf("session-%d", f.session)
}

func (f *fakeEndpoint) forgetSession() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.session++
}

func (f *fakeEndpoint) note(header http.Header) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.calls = append(f.calls, header)
}

func (f *fakeEndpoint) lastCall() http.Header {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.calls[len(f.calls)-1]
}

func (f *fakeEndpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var call fakeCall
	json.Unmarshal(body, &call)
	f.note(r.Header)
	switch {
	case r.Header.Get("Authorization") != "Bearer key":
		w.WriteHeader(http.StatusUnauthorized)
	case r.Method == http.MethodDelete:
		f.deleted = append(f.deleted, r.Header.Get("Mcp-Session-Id"))
	case f.isStateless && r.Header.Get("Mcp-Method") != call.Method:
		w.WriteHeader(http.StatusBadRequest)
	case call.Method == "initialize":
		session := f.currentSession()
		f.mutex.Lock()
		if f.initialSession == "" {
			f.initialSession = session
		}
		f.mutex.Unlock()
		w.Header().Set("Mcp-Session-Id", session)
		f.answer(w, call, fakeGreeting)
	case !f.isStateless && r.Header.Get("Mcp-Session-Id") != f.currentSession():
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"jsonrpc":"2.0","error":{"code":-32001,"message":"Session not found"},"id":null}`)
	case call.Method == "notifications/cancelled":
		f.cancelled.Add(1)
	case call.Method == "":
		f.replies <- string(body)
	case call.Method == "server/discover":
		f.answer(w, call, fakeGreeting)
	case call.Method == "tools/list":
		f.answer(w, call, fakeHTTPTools)
	case call.Method == "tools/call":
		f.run(w, r, call)
	}
}

func (f *fakeEndpoint) answer(w http.ResponseWriter, call fakeCall, result string) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, call.ID, result)
}
