package wait_agent

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"
	"time"
)

type fakeInbox struct{ waited time.Duration }

func (f *fakeInbox) WaitForInput(_ context.Context, wait time.Duration) bool {
	f.waited = wait
	return false
}

func TestWaitTimeoutValidation(t *testing.T) {
	for _, value := range []int{-1, 3_600_001} {
		data, _ := json.Marshal(map[string]any{"timeout_ms": value})
		inbox := &fakeInbox{}
		if _, err := (Tool{Inbox: inbox}).Run(t.Context(), jsontext.Value(data)); err == nil {
			t.Errorf("timeout %d was accepted", value)
		}
	}
	data, _ := json.Marshal(map[string]any{"timeout_ms": 1500})
	inbox := &fakeInbox{}
	if _, err := (Tool{Inbox: inbox}).Run(t.Context(), jsontext.Value(data)); err != nil {
		t.Fatal(err)
	}
	if inbox.waited != 1500*time.Millisecond {
		t.Fatalf("waited %s", inbox.waited)
	}
}
