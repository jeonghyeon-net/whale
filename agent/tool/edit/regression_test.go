package edit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceFileRefusesStaleReplacementThatCannotBeRemoved(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	original, err := openLocked(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	replacement := replacementPath(path)
	if err := os.Mkdir(replacement, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(replacement, "blocker"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err = replaceFile(original, "new")
	if err == nil || !strings.Contains(err.Error(), "remove stale replacement") {
		t.Fatalf("got %v, want a stale replacement error", err)
	}
	wantFile(t, path, "old")
}
