package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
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

func TestEndpointSessionExpiryReleasesInFlightCalls(t *testing.T) {
	t.Parallel()
	fake := &fakeEndpoint{hangStarted: make(chan struct{}, 1)}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	opened := open(t, fmt.Sprintf(`"web":{"type":"http","url":%q,"headers":{"Authorization":"Bearer key"},"timeout":5000}`, server.URL))
	wantNoProblem(t, opened)
	hanging := make(chan error, 1)
	go func() {
		_, err := opened.find(t, "hang-once").Run(t.Context(), jsontext.Value(`{}`))
		hanging <- err
	}()
	select {
	case <-fake.hangStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("the hanging call never reached the endpoint")
	}
	fake.forgetSession()
	wantText(t, opened.mustRun(t, "json", `{}`), "plain")
	select {
	case err := <-hanging:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the hanging call kept waiting for its timeout")
	}
}

func TestEndpointRejectsWrongJSONResponseID(t *testing.T) {
	t.Parallel()
	opened := startEndpoint(t, &fakeEndpoint{})
	opened.mustFail(t, "wrong-id", `{}`, "answer for a different request")
}

func TestEndpointDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()
	var reached atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
	}))
	t.Cleanup(target.Close)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	t.Cleanup(redirect.Close)
	opened := open(t, fmt.Sprintf(`"web":{"type":"http","url":%q,"headers":{"Authorization":"Bearer secret"}}`, redirect.URL))
	wantContains(t, fmt.Sprint(opened.Problems()), "HTTP 302 Found")
	if reached.Load() != 0 {
		t.Fatal("the redirected request reached another server")
	}
}

func TestEndpointCapsErrorBody(t *testing.T) {
	t.Parallel()
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, strings.Repeat("x", 1<<20))
	}))
	t.Cleanup(page.Close)
	opened := open(t, fmt.Sprintf(`"huge":{"url":%q}`, page.URL))
	problems := fmt.Sprint(opened.Problems())
	wantContains(t, problems, "HTTP 500")
	if len(problems) > maxErrorBodyBytes+1024 {
		t.Fatalf("error body was not capped: %d bytes", len(problems))
	}
}

func TestMessageLimitReaderStopsAtLimit(t *testing.T) {
	t.Parallel()
	data, err := io.ReadAll(&messageLimitReader{reader: strings.NewReader("0123456789"), remaining: 10})
	if err != nil || string(data) != "0123456789" {
		t.Fatalf("got %q, %v", data, err)
	}
	_, err = io.ReadAll(&messageLimitReader{reader: strings.NewReader("0123456789a"), remaining: 10})
	if !errors.Is(err, errTooLarge) {
		t.Fatalf("got %v, want %v", err, errTooLarge)
	}
}

func TestHeaderPlanKeepsOnlyMirroredProperties(t *testing.T) {
	t.Parallel()
	plan := newHeaderPlan(jsontext.Value(`{"properties":{"a":{"x-mcp-header":"A"},"b":{"properties":{"c":{"x-mcp-header":"C"}}},"plain":{"type":"string"}}}`))
	if _, found := plan.properties["plain"]; found {
		t.Fatal("a property without x-mcp-header was kept")
	}
	header := http.Header{}
	mirrorArguments(header, plan, jsontext.Value(`{"a":"x","b":{"c":"y"},"plain":"z"}`))
	wantText(t, header.Get("Mcp-Param-A")+" "+header.Get("Mcp-Param-C"), "x y")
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
