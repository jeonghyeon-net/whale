package edit

import (
	"encoding/json/jsontext"
	"os"
	"path/filepath"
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

func save(t *testing.T, directory, content string) string {
	t.Helper()
	path := filepath.Join(directory, "file")
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func wantFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("file has %.200q, want %.200q", got, want)
	}
}

func wantOnlyFile(t *testing.T, directory string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("leftover files: %v", entries)
	}
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.300q, want it to contain %q", text, want)
	}
}
