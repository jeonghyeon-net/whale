package job_output

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"testing"
	"time"
)

type fakeJobs struct{}

func (fakeJobs) Output(_ context.Context, id string, wait time.Duration) (string, error) {
	return fmt.Sprint(id, " ", wait), nil
}

func TestJobOutputPassesArguments(t *testing.T) {
	for arguments, want := range map[string]string{
		`{"job_id": "a"}`:                                                  "a 0s",
		`{"job_id": "a", "timeout_ms": 5}`:                                 "a 0s",
		`{"job_id": "a", "wait": true}`:                                    "a 30s",
		`{"job_id": "a", "wait": true, "timeout_ms": 1500}`:                "a 1.5s",
		`{"job_id": "a", "wait": true, "timeout_ms": 9000000000000000000}`: "a 2562047h47m16.854s",
	} {
		wantResult(t, arguments, want)
	}
}

func TestJobOutputRefusesBadArguments(t *testing.T) {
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

func wantResult(t *testing.T, arguments, want string) {
	t.Helper()
	got, err := Tool{Jobs: fakeJobs{}}.Run(t.Context(), jsontext.Value(arguments))
	if err != nil || got != want {
		t.Fatalf("%s: got %q and error %v, want %q", arguments, got, err, want)
	}
}
