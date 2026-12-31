package apply_patch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMoveUpdateRemovesNewTargetWhenOldFileCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not stop root")
	}
	directory := t.TempDir()
	sourceDir := filepath.Join(directory, "locked")
	if err := os.Mkdir(sourceDir, 0o700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(sourceDir, "old")
	if err := os.WriteFile(source, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	original, err := openLocked(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	if err := os.Chmod(sourceDir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(sourceDir, 0o700)
	target := filepath.Join(directory, "new")
	c := &change{
		operation: &operation{action: update, path: "locked/old", moveTo: "new", hunks: []*hunk{{}}},
		path:      source,
		target:    target,
		original:  original,
		edited:    "new\n",
	}
	err = c.apply()
	wantError(t, err, "could not be removed after writing")
	wantMissing(t, directory, "new")
	wantFile(t, directory, "locked/old", "old\n")
}

func TestReplaceFileRefusesStaleReplacementThatCannotBeRemoved(t *testing.T) {
	directory := folder(t, map[string]string{"f": "old\n"})
	path := filepath.Join(directory, "f")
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
	err = replaceFile(original, "new\n")
	if err == nil || !strings.Contains(err.Error(), "remove stale replacement") {
		t.Fatalf("got %v, want a stale replacement error", err)
	}
	wantFile(t, directory, "f", "old\n")
}
