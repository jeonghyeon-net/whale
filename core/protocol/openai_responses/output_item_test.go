package openai_responses

import (
	"encoding/json/v2"
	"testing"
)

func TestOutputItemSurvivesRoundTrip(t *testing.T) {
	want := `{"type":"reasoning","encrypted_content":"e","id":"r","summary":[]}`

	var item OutputItem
	if err := json.Unmarshal([]byte(want), &item); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(item, json.Deterministic(true))
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}
