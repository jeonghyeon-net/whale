package openai_chat_completions

import (
	"encoding/json/v2"
	"testing"
)

func TestChunkAcceptsNullAndUnknownFields(t *testing.T) {
	data := `{"id":"x","usage":null,"choices":[{"finish_reason":null,"delta":{
		"content":null,"reasoning":"r",
		"tool_calls":[{"index":1,"id":"a","type":"function","function":{"name":"bash","arguments":"{"}}]
	}}]}`

	var chunk Chunk
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		t.Fatal(err)
	}
	delta := chunk.Choices[0].Delta
	call := delta.ToolCalls[0]
	if delta.ReasoningText() != "r" || call.Index != 1 || call.Function.ArgumentsFragment != "{" {
		t.Fatalf("%+v", delta)
	}
}
