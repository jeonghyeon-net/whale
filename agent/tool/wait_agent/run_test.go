package wait_agent

import (
	"context"
	"testing"
	"time"
)

type fakeInbox struct{ waited time.Duration }

func (f *fakeInbox) WaitForInput(_ context.Context, wait time.Duration) bool {
	f.waited = wait
	return false
}

func TestTheAgentWaitsAsLongAsAsked(t *testing.T) {
	for arguments, want := range map[string]time.Duration{`{}`: defaultWait, `{"timeout_ms":1500}`: 1500 * time.Millisecond} {
		wantWait(t, arguments, want)
	}
	if _, err := (Tool{Inbox: &fakeInbox{}}).Run(t.Context(), []byte(`{"timeout_ms":-1}`)); err == nil {
		t.Error("a negative time was accepted")
	}
}

func wantWait(t *testing.T, arguments string, want time.Duration) {
	t.Helper()
	inbox := &fakeInbox{}
	if _, err := (Tool{Inbox: inbox}).Run(t.Context(), []byte(arguments)); err != nil || inbox.waited != want {
		t.Errorf("%s waited %s, %v", arguments, inbox.waited, err)
	}
}
