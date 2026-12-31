package openai_responses

import (
	"reflect"
	"strings"
	"testing"
)

func TestReaderShowsToolCallInProgress(t *testing.T) {
	cases := map[string]Event{
		`{"type":"response.output_item.added","output_index":1,"item":{"type":"function_call","name":"bash"}}`: OutputItemAdded{OutputIndex: 1, Item: {Type: OutputItemFunctionCall, FunctionCall: {Name: "bash"}}},
		`{"type":"response.function_call_arguments.delta","output_index":1,"delta":"{"}`:                       ArgumentsDelta{OutputIndex: 1, Text: "{"},
		`{"type":"response.output_item.done","item":{"type":"function_call","arguments":""}}`:                  OutputItemDone{Item: {Type: OutputItemFunctionCall, FunctionCall: {Arguments: "{}"}}},
		"{\"type\":\"response.output_text.delta\",\"delta\":\"\xff\"}":                                         TextDelta{Text: "\uFFFD"},
	}
	for data, want := range cases {
		requireEvent(t, data, want)
	}
}

func TestReaderRefusesAnOversizedLine(t *testing.T) {
	body := "data: \"" + strings.Repeat("a", maxLineBytes+1) + "\"\n\n"
	reader := newEventReader(strings.NewReader(body))
	if reader.next() || reader.err == nil || !strings.Contains(reader.err.Error(), "token too long") {
		t.Fatalf("%v", reader.err)
	}
}

func requireEvent(t *testing.T, data string, want Event) {
	reader := newEventReader(strings.NewReader("data: " + data + "\n\n"))
	if !reader.next() || !reflect.DeepEqual(reader.event, want) {
		t.Errorf("%v\n got %+v\nwant %+v", reader.err, reader.event, want)
	}
}

func FuzzEventReader(f *testing.F) {
	f.Add("event: error\ndata: {\"message\":\"m\"}\n\ndata: {\"type\":\"response.completed\"}\n\n")
	f.Fuzz(func(t *testing.T, body string) {
		reader := newEventReader(strings.NewReader(body))
		for reader.next() {
		}
	})
}
