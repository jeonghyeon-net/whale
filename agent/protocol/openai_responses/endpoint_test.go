package openai_responses

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func collect(t *testing.T, body string) ([]Event, *Error) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	var events []Event
	var failure *Error
	for event, err := range (Endpoint{URL: server.URL}).Stream(t.Context(), {Model: "m"}) {
		events = append(events, event)
		failure = err
	}
	return events, failure
}

func TestStreamDecodesNamedAndUnnamedEvents(t *testing.T) {
	want := []Event{
		TextDelta{Text: "안"},
		TextDelta{Text: "녕"},
		OutputItemDone{Item: {Type: OutputItemFunctionCall, FunctionCall: {CallID: "a", Name: "bash", Arguments: "{}"}}},
		ResponseDone{Response: {Status: ResponseCompleted}},
	}

	got, err := collect(t, `event: response.created
data: {"type":"response.created"}

event: response.output_text.delta
data: {"type":"response.output_text.delta","delta":"안"}

data: {"type":"response.output_text.delta","delta":"녕"}

data: {"type":"response.output_item.done","item":{"type":"function_call","call_id":"a","name":"bash","arguments":"{}"}}

data: {"type":"response.completed","response":{"status":"completed","usage":null}}

`)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%v\n got %+v\nwant %+v", err, got, want)
	}
}

func TestStreamReportsTruncation(t *testing.T) {
	events, err := collect(t, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"반\"}\n\n")
	if !errors.Is(err, io.ErrUnexpectedEOF) || events[0] != (TextDelta{Text: "반"}) {
		t.Fatalf("%v %+v", err, events)
	}
}

func TestStreamEndsCleanlyAtDone(t *testing.T) {
	events, err := collect(t, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"ok\"}\n\ndata: [DONE]\n\n")
	if err != nil || len(events) != 1 || events[0] != (TextDelta{Text: "ok"}) {
		t.Fatalf("%v %+v", err, events)
	}
}

func TestStreamReportsEveryFailureShape(t *testing.T) {
	bodies := []string{
		`data: {"type":"error","code":"server_error","message":"실패"}`,
		`data: {"type":"error","error":{"code":"server_error","message":"실패"}}`,
		`data: {"type":"response.failed","response":{"error":{"code":"server_error","message":"실패"}}}`,
	}
	for _, body := range bodies {
		requireServerError(t, body)
	}
}

func requireServerError(t *testing.T, body string) {
	_, failure := collect(t, body)
	if failure == nil || failure.Kind != ErrorKindServer || failure.Code != "server_error" || failure.Message != "실패" {
		t.Fatalf("%s: %v", body, failure)
	}
}

func TestStreamStopsWhenCallerStops(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"a\"}\n\n")
	}))
	t.Cleanup(server.Close)
	received := 0
	for range (Endpoint{URL: server.URL}).Stream(t.Context(), {Model: "m"}) {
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
