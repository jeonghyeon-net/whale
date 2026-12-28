package openai_chat_completions

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"
)

func TestRequestMatchesWireFormat(t *testing.T) {
	messages := []Message{
		SystemMessage{Content: "s"},
		UserMessage{Content: {TextContent{Text: "u"}}},
		AssistantMessage{ToolCalls: {{ID: "a", Function: {Name: "bash", Arguments: "{}"}}}},
		ToolMessage{ToolCallID: "a"},
	}
	want := `{"model":"m","messages":[` +
		`{"role":"system","content":"s"},` +
		`{"role":"user","content":[{"type":"text","text":"u"}]},` +
		`{"role":"assistant","content":"","tool_calls":[{"id":"a","type":"function","function":{"name":"bash","arguments":"{}"}}]},` +
		`{"role":"tool","tool_call_id":"a","content":""}` +
		`],"stream":true,"stream_options":{"include_usage":true}}`

	got, err := json.Marshal(Request{Model: "m", Messages: messages})
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}

func TestRequestCarriesProviderSpecificFields(t *testing.T) {
	data, err := json.Marshal(Request{OtherFields: jsontext.Value(`{"thinking":{"type":"enabled"}}`)})
	if err != nil || !bytes.Contains(data, []byte(`"thinking":{"type":"enabled"}`)) {
		t.Fatalf("%v %s", err, data)
	}
}
