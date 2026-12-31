package web_search

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

const oneQuery = `{"queries": ["go"]}`

func TestSearchListsNumberedSources(t *testing.T) {
	service := serve(t, "one", find(`{"results": [
		{"title": "Go\n1.28", "url": "https://go.dev/doc", "publish_date": "2026-12-01", "excerpts": [" Faster\n\n builds ", "more"]},
		{"title": null, "url": "https://example.com/a", "publish_date": null, "excerpts": []}
	]}`))
	want := externalNotice + "\n\n" +
		"1. [Go 1.28](https://go.dev/doc) (2026-12-01) — Faster builds more\n" +
		"2. [example.com](https://example.com/a)\n\n" +
		"Cite the relevant URLs above as markdown links in your answer."
	if got := mustRun(t, oneQuery, service); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestSearchSendsOnlyTheQuery(t *testing.T) {
	var body, key, agent string
	service := serve(t, "one", func(writer http.ResponseWriter, request *http.Request) {
		sent, _ := json.Marshal(receive(request), json.Deterministic(true))
		body, key, agent = string(sent), request.Header.Get("X-Key"), request.UserAgent()
		find(`{"results": []}`)(writer, request)
	})
	service.KeyHeader, service.Key = "X-Key", "secret"
	service.Arguments["list"], service.Arguments["s"] = ArgumentQueryList, ArgumentSession
	wantContains(t, mustRun(t, `{"queries": ["go"], "max_results": 3}`, service), "No results found.")
	want := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"find",` +
		`"arguments":{"list":["go"],"n":3,"q":"go","s":"` + session.String() + `"}}}`
	if body != want || key != "secret" || agent != "whale" {
		t.Fatalf("got %s with key %q from %q", body, key, agent)
	}
}

func TestSearchMergesQueriesInTurns(t *testing.T) {
	service := serve(t, "one", func(writer http.ResponseWriter, request *http.Request) {
		name := strings.Trim(string(receive(request).Params.Arguments["q"]), `"`)
		find(fmt.Sprintf(`{"results": [{"url": "https://same"}, {"url": "https://%s1"}, {"url": "https://%[1]s2"}]}`, name))(writer, request)
	})
	got := mustRun(t, `{"queries": ["a", "b"], "max_results": 4}`, service)
	wantContains(t, got, "1. [same](https://same)\n2. [a1](https://a1)\n3. [b1](https://b1)\n4. [a2](https://a2)\n\n(Showing the first 4")
}

func TestSearchPassesPlainTextThrough(t *testing.T) {
	service := serve(t, "one", respond(200, "text/event-stream", ": hello\n\ndata: {\"method\": \"progress\"}\n\nevent: message\ndata: "+resultWith("Title: A\nURL: https://a")+"\n\n"))
	wantContains(t, mustRun(t, oneQuery, service), "### go\n\nTitle: A\nURL: https://a\n\nCite")
}

func TestSearchFitsTheOutput(t *testing.T) {
	huge := strings.Repeat("가", 1<<20)
	service := serve(t, "one", find(fmt.Sprintf(`{"results": [{"title": "a", "url": "https://a", "excerpts": [%q]}, {"url": "https://b"}]}`, huge)))
	got := mustRun(t, oneQuery, service)
	wantContains(t, got, "가…\n2. [b](https://b)\n\n(Text ending in … is cut.")
	if len(got) > 1300 {
		t.Fatalf("returned %d bytes", len(got))
	}
}

func TestSearchChecksQueries(t *testing.T) {
	wantContains(t, mustFail(t, `{}`), "at least one query")
	wantContains(t, mustFail(t, `{"queries": ["a", " "]}`), "non-empty")
	wantContains(t, mustFail(t, oneQuery), "no search service answered")
}

func TestSearchRefusesTooManyQueriesAndResults(t *testing.T) {
	queries := make([]string, maxQueries+1)
	for i := range queries {
		queries[i] = fmt.Sprintf("q%d", i)
	}
	tooMany, _ := json.Marshal(queries)
	wantContains(t, mustFail(t, `{"queries": `+string(tooMany)+`}`), "at most 8")
	wantContains(t, mustFail(t, `{"queries": ["go"], "max_results": 101}`), "at most 100")
}

func TestSearchRefusesHugeAnswers(t *testing.T) {
	if _, err := readJSON(strings.NewReader(strings.Repeat("x", maxAnswerBytes+1))); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("got %v, want a too-large error", err)
	}
	line := "data: " + strings.Repeat("x", maxEventLineBytes) + "\n\n"
	if _, err := readEvents(strings.NewReader(line)); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("got %v, want a too-large error for a huge SSE line", err)
	}
	var event strings.Builder
	for range 3 {
		event.WriteString("data: ")
		event.WriteString(strings.Repeat("x", maxEventBytes/2))
		event.WriteByte('\n')
	}
	event.WriteByte('\n')
	if _, err := readEvents(strings.NewReader(event.String())); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("got %v, want a too-large error for a huge SSE event", err)
	}
}

func TestSearchDoesNotWaitForErrorStream(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	service := serve(t, "error", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.WriteHeader(http.StatusServiceUnavailable)
		writer.(http.Flusher).Flush()
		select {
		case <-request.Context().Done():
		case <-release:
		}
	})
	service.MaxSilenceSeconds = 1
	start := time.Now()
	got := mustFail(t, oneQuery, service)
	wantContains(t, got, "503 Service Unavailable")
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Fatalf("waited %s for an error response stream", elapsed)
	}
}
