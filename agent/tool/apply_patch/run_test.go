package apply_patch

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func runPatch(t *testing.T, directory, patch string) (string, error) {
	t.Helper()
	arguments, _ := json.Marshal(map[string]string{"input": "*** Begin Patch\n" + patch + "\n*** End Patch"})
	return Tool{Directory: directory}.Run(t.Context(), jsontext.Value(arguments))
}

func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	directory := t.TempDir()
	for name, content := range files {
		os.WriteFile(filepath.Join(directory, name), []byte(content), 0o750)
	}
	return directory
}

func wantFile(t *testing.T, directory, name, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(directory, name))
	if err != nil || string(got) != want {
		t.Errorf("%s has %q (%v), want %q", name, got, err, want)
	}
}

func wantMissing(t *testing.T, directory, name string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(directory, name)); err == nil {
		t.Errorf("%s exists", name)
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestOnePatchChangesManyFiles(t *testing.T) {
	directory := folder(t, map[string]string{"a": "1\n2\n3\n4\n5\n", "old": "x\ny\n", "gone": "bye\n"})
	text, err := runPatch(t, directory, `*** Update File: a
@@
 1
-2
+two
@@ 4
-5
+five
+six
*** Update File: old
*** Move to: deep/new
@@
 x
-y
+z
*** Add File: b/c
+hello
+
*** Delete File: gone`)
	if err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "a", "1\ntwo\n3\n4\nfive\nsix\n")
	wantFile(t, directory, "deep/new", "x\nz\n")
	wantFile(t, directory, "b/c", "hello\n\n")
	wantMissing(t, directory, "old")
	wantMissing(t, directory, "gone")
	if info, _ := os.Stat(filepath.Join(directory, "deep/new")); info.Mode().Perm() != 0o750 {
		t.Errorf("the mode became %v", info.Mode())
	}
	if !strings.Contains(text, "A "+filepath.Join(directory, "b/c")) {
		t.Errorf("got %q", text)
	}
}

func TestBadPatchChangesNothing(t *testing.T) {
	cases := map[string]string{
		"were not found": "*** Update File: a\n@@\n-1\n+one\n*** Update File: b\n@@\n-nothing\n+x",
		"already exists": "*** Update File: a\n@@\n-1\n+one\n*** Add File: b\n+x",
		"no such file":   "*** Update File: a\n@@\n-1\n+one\n*** Delete File: missing",
		"appears twice":  "*** Update File: a\n@@\n-1\n+one\n*** Update File: ./a\n@@\n-2\n+two",
		"were not found; read the file again and copy them exactly:\n9": "*** Update File: a\n@@\n-9\n+x\n@@\n 1\n 2\n 3",
		"line after @@":   "*** Update File: a\n@@ missing\n-1\n+one",
		"line 2":          "stray\n*** Delete File: a",
		"line 3":          "*** Add File: c\nno plus",
		"changes nothing": "*** Update File: a",
	}
	for want, patch := range cases {
		directory := folder(t, map[string]string{"a": "1\n2\n", "b": "b\n"})
		_, err := runPatch(t, directory, patch)
		wantError(t, err, want)
		wantFile(t, directory, "a", "1\n2\n")
		wantFile(t, directory, "b", "b\n")
		wantMissing(t, directory, "c")
	}
}

func TestSloppyHunksKeepTheOriginalLines(t *testing.T) {
	cases := []struct{ before, hunk, after string }{
		{"a  \r\nb\r\nc\r\n", " a\n-b\n+B", "a  \r\nB\r\nc\r\n"},
		{"\tsay(“hi”)\nb\n", " say(\"hi\")\n-b\n+B", "\tsay(“hi”)\nB\n"},
		{"a\nb", "-b\n+B\n", "a\nB\n"},
		{"x\ny\nx\n", "-x\n+end\n*** End of File", "x\ny\nend\n"},
		{"a\nb\n", "+last", "a\nb\nlast\n"},
		{"", "+first", "first\n"},
		{"a\n", "-a", ""},
	}
	for _, one := range cases {
		directory := folder(t, map[string]string{"f": one.before})
		runPatch(t, directory, "*** Update File: f\n@@\n"+one.hunk)
		wantFile(t, directory, "f", one.after)
	}
}

func TestAdditionGoesBelowItsAnchor(t *testing.T) {
	directory := folder(t, map[string]string{"f": "type A\n run\ntype B\n run\n"})
	if _, err := runPatch(t, directory, "*** Update File: f\n@@ type B\n@@  run\n+ stop"); err != nil {
		t.Fatal(err)
	}
	wantFile(t, directory, "f", "type A\n run\ntype B\n run\n stop\n")
}

func TestStoppedPatchSaysWhatWasDone(t *testing.T) {
	directory := folder(t, nil)
	_, err := runPatch(t, directory, "*** Add File: new\n+x\n*** Add File: new/below\n+y\n*** Add File: last\n+z")
	wantError(t, err, "already applied: A "+filepath.Join(directory, "new")+"\nnot applied: 1 more")
	wantMissing(t, directory, "last")
}

func TestFirstChangeFailureSaysNothingWasApplied(t *testing.T) {
	directory := folder(t, nil)
	blocker := filepath.Join(directory, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var content strings.Builder
	content.WriteString("hi\n")
	changes := []*change{
		{
			operation: &operation{action: add, path: filepath.Join(blocker, "child"), content: content},
			path:      filepath.Join(blocker, "child"),
		},
	}
	_, err := applyAll(changes)
	wantError(t, err, "already applied: (none)\nnot applied: 0 more")
	wantError(t, err, "the patch stopped at A "+filepath.Join(blocker, "child"))
}

func TestPatchRefusesCanceledContext(t *testing.T) {
	directory := folder(t, map[string]string{"f": "old\n"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	arguments, _ := json.Marshal(map[string]string{"input": "*** Begin Patch\n*** Update File: f\n@@\n-old\n+new\n*** End Patch"})
	_, err := (Tool{Directory: directory}).Run(ctx, jsontext.Value(arguments))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	wantFile(t, directory, "f", "old\n")
}

func TestPatchCancelsWhileWaitingForLock(t *testing.T) {
	directory := folder(t, map[string]string{"f": "old\n"})
	path := filepath.Join(directory, "f")
	holder, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	arguments, _ := json.Marshal(map[string]string{"input": "*** Begin Patch\n*** Update File: f\n@@\n-old\n+new\n*** End Patch"})
	t.Run("caller cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		timer := time.AfterFunc(50*time.Millisecond, cancel)
		defer timer.Stop()
		defer cancel()
		if _, err := (Tool{Directory: directory}).Run(ctx, jsontext.Value(arguments)); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		wantFile(t, directory, "f", "old\n")
	})
	t.Run("own timeout", func(t *testing.T) {
		if _, err := openLockedFor(t.Context(), path, 50*time.Millisecond); err != errFileBusy {
			t.Fatalf("got %v, want %v", err, errFileBusy)
		}
		wantFile(t, directory, "f", "old\n")
	})
}
