package openai_chat_completions

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func serve(t *testing.T, handler http.HandlerFunc) Endpoint {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return {URL: server.URL, HTTPClient: server.Client()}
}

func replyWith(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, body) }
}

func collect(t *testing.T, endpoint Endpoint) (AssistantMessage, *Error) {
	var builder AssistantMessageBuilder
	var failure *Error
	for chunk, err := range endpoint.Stream(t.Context(), {Model: "m"}) {
		addChoices(&builder, chunk.Choices)
		failure = err
	}
	return builder.Message(), failure
}

func addChoices(builder *AssistantMessageBuilder, choices []Choice) {
	for _, choice := range choices {
		builder.Add(choice.Delta)
	}
}

func TestStreamBuildsMessageFromInterleavedToolCalls(t *testing.T) {
	endpoint := serve(t, replyWith(`: keep-alive

data: {"choices":[{"delta":{"reasoning":"r","content":"안"}}]}

data: {"choices":[{"delta":{"content":"녕","tool_calls":[{"index":0,"id":"a","function":{"name":"read","arguments":"{"}}]}}]}

data: {"choices":[{"delta":{"tool_calls":[{"index":1,"id":"b","function":{"name":"bash","arguments":"{}"}}]}}]}

data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"}"}}]},"finish_reason":"tool_calls"}]}

data: {"choices":[],"usage":{"prompt_tokens":3}}

data: [DONE]

`))
	want := AssistantMessage{Content: "안녕", Reasoning: "r", ToolCalls: {
		{ID: "a", Function: {Name: "read", Arguments: "{}"}},
		{ID: "b", Function: {Name: "bash", Arguments: "{}"}},
	}}

	got, err := collect(t, endpoint)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%v\n got %+v\nwant %+v", err, got, want)
	}
}

func TestStreamReportsTruncation(t *testing.T) {
	message, err := collect(t, serve(t, replyWith("data: {\"choices\":[{\"delta\":{\"content\":\"반\"}}]}\n\n")))
	if !errors.Is(err, io.ErrUnexpectedEOF) || message.Content != "반" {
		t.Fatalf("%v %+v", err, message)
	}
}

func TestStreamEndsCleanlyAtDone(t *testing.T) {
	message, err := collect(t, serve(t, replyWith(
		"data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")))
	if err != nil || message.Content != "ok" {
		t.Fatalf("%v %+v", err, message)
	}
}

func TestStreamStopsWaitingAfterFinishReason(t *testing.T) {
	endpoint := serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\n")
		w.(http.Flusher).Flush()
		time.Sleep(20 * time.Millisecond)
		io.WriteString(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":3}}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	start := time.Now()
	var gotUsage bool
	var failure *Error
	for chunk, err := range endpoint.Stream(t.Context(), {Model: "m"}) {
		failure = err
		if chunk.Usage.PromptTokens == 3 {
			gotUsage = true
		}
	}
	if failure != nil || !gotUsage || time.Since(start) > postFinishGrace+2*time.Second {
		t.Fatalf("%v usage=%v elapsed=%s", failure, gotUsage, time.Since(start))
	}
}

func TestStreamReportsMidStreamError(t *testing.T) {
	_, failure := collect(t, serve(t, replyWith(`data: {"error":{"message":"과부하","code":502}}`)))
	if failure == nil || failure.Kind != ErrorKindServer || failure.Message != "과부하" {
		t.Fatal(failure)
	}
}

func TestStreamReportsRateLimit(t *testing.T) {
	endpoint := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "2")
		http.Error(w, `{"error":{"message":"천천히","code":null}}`, http.StatusTooManyRequests)
	})
	_, failure := collect(t, endpoint)
	if failure == nil || failure.RetryAfter != 2*time.Second || failure.Kind != ErrorKindRateLimited || failure.Message != "천천히" {
		t.Fatal(failure)
	}
}

func TestStreamSendsExactContentLength(t *testing.T) {
	var announced, received int64
	endpoint := serve(t, func(w http.ResponseWriter, r *http.Request) {
		announced = r.ContentLength
		received, _ = io.Copy(io.Discard, r.Body)
	})
	collect(t, endpoint)
	if announced != received || received == 0 {
		t.Fatalf("%d != %d", announced, received)
	}
}

func TestStreamStopsWhenCallerStops(t *testing.T) {
	endpoint := serve(t, replyWith("data: {\"choices\":[]}\n\ndata: {\"choices\":[]}\n\n"))
	received := 0
	for range endpoint.Stream(t.Context(), {Model: "m"}) {
		received++
		break
	}
	if received != 1 {
		t.Fatal(received)
	}
}

func TestBrokenTextIsStillSent(t *testing.T) {
	var received []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received, _ = io.ReadAll(r.Body)
	}))
	t.Cleanup(server.Close)
	for range (Endpoint{URL: server.URL}).Stream(t.Context(), {Model: "a\xffb"}) {
	}
	if !bytes.Contains(received, []byte("a\uFFFDb")) {
		t.Fatalf("%s", received)
	}
}
