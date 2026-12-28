package openai_chat_completions

import (
	"encoding/json/v2"
	"testing"
)

func TestUserContentMatchesWireFormat(t *testing.T) {
	content := []UserContent{
		ImageContent{ImageURL: {URL: {MediaType: "image/png", Data: []byte("i")}}},
		PDFContent{File: {Filename: "a.pdf", Data: PDF("f")}},
		AudioContent{InputAudio: {Data: []byte("a"), Format: AudioFormatWAV}},
	}
	want := `[{"type":"image_url","image_url":{"url":"data:image/png;base64,aQ=="}},` +
		`{"type":"file","file":{"filename":"a.pdf","file_data":"data:application/pdf;base64,Zg=="}},` +
		`{"type":"input_audio","input_audio":{"data":"YQ==","format":"wav"}}]`

	got, err := json.Marshal(content)
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}
