package wait_agent

import (
	"context"
	"errors"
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

func TestAnOverflowingTimeoutIsRefused(t *testing.T) {
	inbox := &fakeInbox{}
	if _, err := (Tool{Inbox: inbox}).Run(t.Context(), []byte(`{"timeout_ms":9223372036854775807}`)); err == nil || inbox.waited != 0 {
		t.Fatalf("waited %s, %v", inbox.waited, err)
	}
}

func TestACanceledWaitReturnsNoResult(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	inbox := &pendedInbox{}
	text, err := (Tool{Inbox: inbox}).Run(ctx, []byte(`{}`))
	if text != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %q, %v", text, err)
	}
}

type pendedInbox struct{}

func (pendedInbox) WaitForInput(context.Context, time.Duration) bool { return true }
