package web_search

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSearchTriesTheNextService(t *testing.T) {
	var calls atomic.Int32
	limited := serve(t, "limited", func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		writer.Header().Set("Retry-After", "60")
		respond(429, "text/plain", "slow down")(writer, request)
	})
	good := serve(t, "good", find(`{"results": [{"url": "https://a"}]}`))
	for range 3 {
		wantContains(t, mustRun(t, oneQuery, limited, good), "https://a")
	}
	if calls.Load() != 1 {
		t.Fatalf("asked the limited service %d times", calls.Load())
	}
	if wait := limited.refusals.remaining(); wait < 50*time.Second || wait > time.Minute {
		t.Fatalf("waits %s", wait)
	}
}

func TestSearchNamesEveryFailedService(t *testing.T) {
	refusal := `{"result": {"isError": true, "content": [{"text": "limit reached"}]}}`
	got := mustFail(t, oneQuery,
		serve(t, "a", respond(200, "application/json", refusal)),
		serve(t, "b", respond(200, "text/event-stream", "data: "+`{"error": {"code": 1, "message": "no such tool"}}`+"\n\n")),
		serve(t, "c", respond(403, "application/json", `{"error": {"message": "bad key"}}`)),
		serve(t, "d", respond(500, "text/html", "<p>")),
		serve(t, "e", respond(200, "application/json", "{")),
		serve(t, "h", respond(200, "", "{}")),
		serve(t, "f", respond(200, "text/event-stream", "event: ping\n\n")),
		&Service{Name: "g", URL: "http://127.0.0.1:1"},
	)
	for _, want := range []string{
		"a: limit reached\n", "b: no such tool\n", "c: 403 Forbidden: bad key\n", "d: 500 Internal Server Error\n",
		"e: unexpected answer", "f: the answer has no result\n", "connection refused",
	} {
		wantContains(t, got, want)
	}
}

func TestSearchKeepsWhatSucceeded(t *testing.T) {
	answers := map[string]http.HandlerFunc{`"x"`: respond(500, "", ""), `"y"`: find(`{"results": [{"url": "https://a"}]}`)}
	service := serve(t, "one", func(writer http.ResponseWriter, request *http.Request) {
		answers[string(receive(request).Params.Arguments["q"])](writer, request)
	})
	got := mustRun(t, `{"queries": ["x", "y"]}`, service)
	wantContains(t, got, "1. [a](https://a)\n\n(The search for \"x\" failed: no search service answered\none: 500")
}

func TestRefusalsGrowUntilSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var refusals refusals
		wantWait(t, &refusals, time.Second)
		wantWait(t, &refusals, time.Second)
		time.Sleep(time.Second)
		wantWait(t, &refusals, 2*time.Second)
		time.Sleep(2 * time.Second)
		wantWait(t, &refusals, 4*time.Second)
		guess := refusals.guess
		refusals.add(time.Hour)
		if refusals.guess != guess {
			t.Fatalf("server backoff changed guess from %s to %s", guess, refusals.guess)
		}
		refusals.clear()
		wantWait(t, &refusals, time.Second)
	})
}

func wantWait(t *testing.T, refusals *refusals, want time.Duration) {
	t.Helper()
	refusals.add(0)
	if got := refusals.remaining(); got != want {
		t.Fatalf("waits %s, want %s", got, want)
	}
}

type silentServer struct{}

func (silentServer) RoundTrip(request *http.Request) (*http.Response, error) {
	<-request.Context().Done()
	return nil, request.Context().Err()
}

func useSilentServer(t *testing.T) {
	previous := http.DefaultClient.Transport
	http.DefaultClient.Transport = silentServer{}
	t.Cleanup(func() { http.DefaultClient.Transport = previous })
}

func TestSearchGivesUpOnSilentServices(t *testing.T) {
	useSilentServer(t)
	synctest.Test(t, func(t *testing.T) {
		got := mustFail(t, oneQuery, &Service{Name: "a"}, &Service{Name: "b", MaxSilenceSeconds: 5})
		wantContains(t, got, "a: sent nothing for 30s\nb: sent nothing for 5s")
	})
}

func TestSearchStopsWhenCanceled(t *testing.T) {
	useSilentServer(t)
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(time.Millisecond, cancel)
	service := &Service{Name: "a"}
	if _, err := (Tool{Services: {service}}).Run(ctx, []byte(oneQuery)); err != context.Canceled {
		t.Fatalf("got %v", err)
	}
	if service.refusals.remaining() > 0 {
		t.Fatal("a canceled search counts as a refusal")
	}
}
