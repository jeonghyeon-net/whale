package job_kill

import (
	"encoding/json/jsontext"
	"testing"
)

type fakeJobs struct{}

func (fakeJobs) Kill(id, reason string) (string, error) { return id + " " + reason, nil }

func TestJobKillPassesArguments(t *testing.T) {
	got, err := Tool{Jobs: fakeJobs{}}.Run(t.Context(), jsontext.Value(`{"job_id": "a", "reason": "done"}`))
	if err != nil || got != "a done" {
		t.Fatalf("got %q and error %v", got, err)
	}
	for _, arguments := range []string{`{}`, `{"job_id": 1}`, `{"job_id": `} {
		wantFailure(t, arguments)
	}
}

func TestParametersAreValidJSON(t *testing.T) {
	if !(Tool{}).Parameters().IsValid() {
		t.Fatal("invalid JSON")
	}
}

func wantFailure(t *testing.T, arguments string) {
	t.Helper()
	if got, err := (Tool{Jobs: fakeJobs{}}).Run(t.Context(), jsontext.Value(arguments)); err == nil {
		t.Fatalf("%s: got %q, want an error", arguments, got)
	}
}
