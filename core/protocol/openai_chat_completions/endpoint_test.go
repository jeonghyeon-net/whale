package openai_chat_completions

import (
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

func collect(t *testing.T, endpoint Endpoint) (AssistantMessage, error) {
	var builder AssistantMessageBuilder
	var failure error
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
	if err != io.ErrUnexpectedEOF || message.Content != "반" {
		t.Fatalf("%v %+v", err, message)
	}
}

func TestStreamReportsMidStreamError(t *testing.T) {
	_, err := collect(t, serve(t, replyWith(`data: {"error":{"message":"과부하","code":502}}`)))
	failure, ok := errors.AsType[*Error](err)
	if !ok || failure.Code != "502" || !failure.Retryable() {
		t.Fatalf("%v", err)
	}
}

func TestStreamReportsRateLimit(t *testing.T) {
	endpoint := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "2")
		http.Error(w, `{"error":{"message":"천천히","code":null}}`, http.StatusTooManyRequests)
	})
	_, err := collect(t, endpoint)
	failure, ok := errors.AsType[*Error](err)
	if !ok || failure.RetryAfter != 2*time.Second || !failure.Retryable() || failure.Message != "천천히" {
		t.Fatalf("%v", err)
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
