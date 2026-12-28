package mcp

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEndpointAnswersAsJSONAndAsEvents(t *testing.T) {
	t.Parallel()
	fake := &fakeEndpoint{}
	opened := startEndpoint(t, fake)
	wantText(t, opened.mustRun(t, "json", `{}`), "plain")
	header := fake.lastCall()
	wantText(t, header.Get("Mcp-Session-Id")+" "+header.Get("Mcp-Protocol-Version")+" "+header.Get("User-Agent"), "session-0 2025-06-18 whale")
	wantText(t, header.Get("Mcp-Method"), "")
	wantContains(t, opened.mustRun(t, "events", `{}`), `"id":9,"error":{"code":-32601`)
	opened.mustFail(t, "cut", `{}`, "the connection closed before the answer arrived; the call may have run")
	opened.mustFail(t, "broken", `{}`, "HTTP 500 Internal Server Error: database is down")
	opened.Close()
	wantText(t, strings.Join(fake.deleted, " "), "session-0")
	opened.mustFail(t, "json", `{}`, "the server was closed")
}

func TestEndpointTimesOutOnlyWhenSilent(t *testing.T) {
	t.Parallel()
	opened := startEndpoint(t, &fakeEndpoint{})
	opened.mustFail(t, "hang", `{}`, "request timed out: no answer for 300ms")
	wantText(t, opened.mustRun(t, "beat", `{}`), "alive")
}

func TestExpiredSessionIsReplacedForAllCalls(t *testing.T) {
	t.Parallel()
	fake := &fakeEndpoint{}
	opened := startEndpoint(t, fake)
	for range 3 {
		fake.forgetSession()
		opened.runTwentyTimes(t, "json")
	}
	opened.Close()
	wantText(t, strings.Join(fake.deleted, " "), "session-3")
}

func (s *Servers) runTwentyTimes(t *testing.T, name string) {
	t.Helper()
	var calls sync.WaitGroup
	for range 20 {
		calls.Go(func() { s.mustRun(t, name, `{}`) })
	}
	calls.Wait()
}

func TestCancelledCallTellsTheEndpoint(t *testing.T) {
	t.Parallel()
	fake := &fakeEndpoint{}
	opened := startEndpoint(t, fake)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := opened.find(t, "hang").Run(ctx, jsontext.Value(`{}`)); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	eventually(t, "the endpoint hears about it", func() bool { return fake.cancelled.Load() == 1 })
}

func TestStatelessEndpointGetsMirroredHeaders(t *testing.T) {
	t.Parallel()
	fake := &fakeEndpoint{isStateless: true}
	opened := startEndpoint(t, fake)
	opened.mustRun(t, "région", `{"where":{"zone":" a"},"n":42,"no":null}`)
	header := fake.lastCall()
	wantText(t, header.Get("Mcp-Protocol-Version")+" "+header.Get("Mcp-Method")+" "+header.Get("Mcp-Name"), "2026-07-28 tools/call =?base64?csOpZ2lvbg==?=")
	wantText(t, header.Get("Mcp-Param-Zone")+" "+header.Get("Mcp-Param-N"), "=?base64?IGE=?= 42")
	if _, found := header["Mcp-Param-No"]; found || header.Get("Mcp-Session-Id") != "" {
		t.Fatal(header)
	}
}

func TestUnreachableEndpointsAreExplained(t *testing.T) {
	t.Parallel()
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, "<html>")
	}))
	defer page.Close()
	locked := httptest.NewServer(&fakeEndpoint{})
	defer locked.Close()
	opened := open(t, fmt.Sprintf(`"page":{"url":%q},"locked":{"url":%q},"down":{"url":"http://127.0.0.1:1/?key=secret"}`, page.URL, locked.URL))
	problems := fmt.Sprint(opened.Problems())
	wantContains(t, problems, `"page": HTTP 404 Not Found: no explanation`)
	wantContains(t, problems, `"locked": the server asks for authorization (HTTP 401)`)
	wantContains(t, problems, `"down": dial tcp 127.0.0.1:1`)
	if strings.Contains(problems, "secret") || strings.Contains(problems, "<html>") {
		t.Fatal(problems)
	}
}
