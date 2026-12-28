package web_search

import (
	"strings"
	"testing"
)

func TestEventsMaySpanLines(t *testing.T) {
	for _, body := range []string{
		"data:\n\ndata: {\"result\":\ndata: {\"content\":[{\"text\":\"a\"}]}}\n\n",
		"id: 1\ndata:\n\n\n\ndata: {\"result\":{\"content\":[{\"text\":\"a\"}]}}",
	} {
		wantEvent(t, body, "a")
	}
	if found, err := readEvents(strings.NewReader("data:\n\n")); found != nil || err != nil {
		t.Error(found, err)
	}
}

func wantEvent(t *testing.T, body, want string) {
	t.Helper()
	found, err := readEvents(strings.NewReader(body))
	if err != nil || found == nil || found.text() != want {
		t.Errorf("%q gave %v, %v", body, found, err)
	}
}
