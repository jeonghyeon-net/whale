package openai_responses

import (
	"bytes"
	"encoding/json/v2"
	"testing"
)

func TestAppendingInputKeepsPrefixIdentical(t *testing.T) {
	var reasoning OutputItem
	data := `{"type":"reasoning","id":"r","summary":[],"encrypted_content":"e","status":"completed"}`
	if err := json.Unmarshal([]byte(data), &reasoning); err != nil {
		t.Fatal(err)
	}
	input := []InputItem{UserMessage{Content: {TextContent{Text: "u"}}}, reasoning}
	for range 100 {
		requireSamePrefix(t, input, append(input, reasoning))
	}
}

func requireSamePrefix(t *testing.T, shorter, longer []InputItem) {
	before, _ := json.Marshal(shorter)
	after, _ := json.Marshal(longer)
	if !bytes.HasPrefix(after, before[:len(before)-1]) {
		t.Fatalf("\n%s\n%s", before, after)
	}
}
