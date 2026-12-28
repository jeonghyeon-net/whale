package openai_chat_completions

import (
	"encoding/json/v2"
	"testing"
)

func TestRequestMatchesWireFormat(t *testing.T) {
	request := Request{
		Model: "m",
		Messages: {
			SystemMessage{Content: "s"},
			UserMessage{Content: {TextContent{Text: "u"}, ImageContent{ImageURL: {URL: "i"}}}},
			AssistantMessage{ToolCalls: {{ID: "a", Function: {Name: "bash", Arguments: "{}"}}}},
			ToolMessage{ToolCallID: "a"},
		},
	}
	want := `{"model":"m","messages":[` +
		`{"role":"system","content":"s"},` +
		`{"role":"user","content":[{"type":"text","text":"u"},{"type":"image_url","image_url":{"url":"i"}}]},` +
		`{"role":"assistant","content":"","tool_calls":[{"id":"a","type":"function","function":{"name":"bash","arguments":"{}"}}]},` +
		`{"role":"tool","tool_call_id":"a","content":""}` +
		`],"stream":true,"stream_options":{"include_usage":true}}`

	got, err := json.Marshal(request)
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}
