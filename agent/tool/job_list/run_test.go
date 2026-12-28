package job_list

import (
	"encoding/json/jsontext"
	"testing"
)

type fakeJobs struct{}

func (fakeJobs) List() string { return "list" }

func TestJobListReturnsTheList(t *testing.T) {
	got, err := Tool{Jobs: fakeJobs{}}.Run(t.Context(), jsontext.Value(`{}`))
	if err != nil || got != "list" {
		t.Fatalf("got %q and error %v", got, err)
	}
	if !(Tool{}).Parameters().IsValid() {
		t.Fatal("invalid JSON")
	}
}
