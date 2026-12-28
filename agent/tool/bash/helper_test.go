package bash

import (
	"encoding/json/jsontext"
	"strings"
	"testing"
)

func mustRun(t *testing.T, directory string, arguments string) string {
	t.Helper()
	text, err := Tool{Directory: directory}.Run(t.Context(), jsontext.Value(arguments))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func mustFail(t *testing.T, directory string, arguments string) string {
	t.Helper()
	text, err := Tool{Directory: directory}.Run(t.Context(), jsontext.Value(arguments))
	if err == nil {
		t.Fatalf("got %q, want an error", text)
	}
	return err.Error()
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.300q, want it to contain %q", text, want)
	}
}
