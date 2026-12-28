package apply_patch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMovingNeverLosesAFile(t *testing.T) {
	directory := folder(t, map[string]string{"a": "1\n", "b": "2\n"})
	_, err := runPatch(t, directory, "*** Update File: a\n*** Move to: c\n*** Update File: b\n*** Move to: c")
	wantError(t, err, "appears twice")
	wantFile(t, directory, "a", "1\n")
	wantFile(t, directory, "b", "2\n")
	wantMissing(t, directory, "c")
}

func TestAMoveKeepsEveryByte(t *testing.T) {
	directory := folder(t, map[string]string{"a": "\x00\xff no newline"})
	if _, err := runPatch(t, directory, "*** Update File: a\n*** Move to: deep/b"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "deep/b", "\x00\xff no newline")
	wantMissing(t, directory, "a")
}

func TestAnEditedMoveKeepsTheMode(t *testing.T) {
	directory := folder(t, map[string]string{"a": "1\n"})
	os.Chmod(filepath.Join(directory, "a"), 0o600)
	if _, err := runPatch(t, directory, "*** Update File: a\n*** Move to: b\n@@\n-1\n+2"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "b", "2\n")
	wantMissing(t, directory, "a")
	if info, _ := os.Stat(filepath.Join(directory, "b")); info.Mode().Perm() != 0o600 {
		t.Error(info.Mode())
	}
}

func TestOneFileUnderTwoNamesIsRefusedAtOnce(t *testing.T) {
	directory := folder(t, map[string]string{"a": "1\n"})
	os.Symlink("a", filepath.Join(directory, "link"))
	started := time.Now()
	_, err := runPatch(t, directory, "*** Update File: a\n@@\n-1\n+2\n*** Update File: link\n@@\n-1\n+3")
	wantError(t, err, "appears twice")
	if time.Since(started) > time.Second {
		t.Error("it waited for its own lock")
	}
}

func TestLineEndsAndByteOrderMarkStay(t *testing.T) {
	directory := folder(t, map[string]string{"dos": "a\r\nb\r\nc", "bom": "\ufefffirst\nlast\n"})
	_, err := runPatch(t, directory, "*** Update File: dos\n@@\n c\n+d\n*** Update File: bom\n@@\n-first\n+1st\n last")
	if err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "dos", "a\r\nb\r\nc\r\nd\r\n")
	wantFile(t, directory, "bom", "\ufeff1st\nlast\n")
}
