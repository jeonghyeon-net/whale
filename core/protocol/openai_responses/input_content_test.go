package openai_responses

import (
	"encoding/json/v2"
	"testing"
)

func TestInputContentMatchesWireFormat(t *testing.T) {
	content := []InputContent{
		ImageContent{ImageURL: {MediaType: "image/png", Data: []byte("i")}},
		FileContent{Filename: "a.pdf", FileData: {MediaType: "application/pdf", Data: []byte("f")}},
		AudioContent{AudioURL: {MediaType: "audio/wav", Data: []byte("a")}},
	}
	want := `[{"type":"input_image","image_url":"data:image/png;base64,aQ=="},` +
		`{"type":"input_file","filename":"a.pdf","file_data":"data:application/pdf;base64,Zg=="},` +
		`{"type":"input_audio","audio_url":"data:audio/wav;base64,YQ=="}]`

	got, err := json.Marshal(content)
	if err != nil || string(got) != want {
		t.Fatalf("%v\n got %s\nwant %s", err, got, want)
	}
}
