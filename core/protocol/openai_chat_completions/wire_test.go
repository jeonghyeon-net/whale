package openai_chat_completions

import (
	"encoding/json/v2"
	"testing"
)

func TestRequest(t *testing.T) {
	got, err := json.Marshal(Request{
		Model:    "m",
		Messages: {{Role: "user", Content: "안녕"}, {Role: "tool", Content: "", ToolCallID: "a"}},
		Extra:    {"thinking": []byte(`{"type":"enabled"}`)},
	}, json.Deterministic(true))
	want := `{"model":"m","messages":[{"role":"user","content":"안녕"},{"role":"tool","content":"","tool_call_id":"a"}],"stream":false,"thinking":{"type":"enabled"}}`
	if err != nil || string(got) != want {
		t.Fatalf("%v\n%s", err, got)
	}
}

func TestChunk(t *testing.T) {
	var chunk Chunk
	err := json.Unmarshal([]byte(`{
		"id": "무시",
		"choices": [{"finish_reason": null, "delta": {"content": null, "tool_calls": [
			{"index": 1, "id": "a", "function": {"name": "bash", "arguments": "{"}, "extra_content": {"google": 1}}
		]}}],
		"usage": null
	}`), &chunk)
	if err != nil {
		t.Fatal(err)
	}
	call := chunk.Choices[0].Delta.ToolCalls[0]
	if call.Index != 1 || call.Function.Name != "bash" || string(call.Extra["extra_content"]) != `{"google": 1}` {
		t.Fatalf("%+v", call)
	}
}
