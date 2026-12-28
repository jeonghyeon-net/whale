package openai_responses

import (
	"encoding/json/v2"
	"testing"
)

// 받은 추론 기록이 한 글자도 바뀌지 않고 돌아가야 한다.
func TestItemRoundTrip(t *testing.T) {
	item := `{"type":"reasoning","id":"r","summary":[],"encrypted_content":"비밀","status":"completed"}`
	var event Event
	if err := json.Unmarshal([]byte(`{"type":"response.output_item.done","item":`+item+`}`), &event); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(event.Item)
	if err != nil || string(got) != item {
		t.Fatalf("%v\n%s", err, got)
	}
}

func TestEvent(t *testing.T) {
	var failed, broken Event
	if err := json.Unmarshal([]byte(`{"type":"response.failed","response":{"error":{"message":"실패"},"usage":null}}`), &failed); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"type":"error","code":null,"message":"끊김"}`), &broken); err != nil {
		t.Fatal(err)
	}
	if failed.Response.Error.Message != "실패" || broken.Message != "끊김" {
		t.Fatalf("%+v\n%+v", failed, broken)
	}
}
