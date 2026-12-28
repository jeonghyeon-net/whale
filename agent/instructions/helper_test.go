package instructions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func save(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func want(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got:\n%.2000s\nwant:\n%.2000s", got, want)
	}
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.1000q, want it to contain %q", text, want)
	}
}

func framed(blocks ...string) string {
	return "<system-reminder>\n" + strings.Join(blocks, "\n\n") + "\n</system-reminder>"
}
