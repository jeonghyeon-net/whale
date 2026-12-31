package edit

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestEditReplacesOnce(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "one two three")
	mustRun(t, directory, `{"file_path": "file", "old_string": "two ", "new_string": ""}`)
	wantFile(t, path, "one three")
}

func TestEditRefusesCanceledContext(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "before")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	arguments := jsontext.Value(`{"file_path": "file", "old_string": "before", "new_string": "after"}`)
	if _, err := (Tool{Directory: directory}).Run(ctx, arguments); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	wantFile(t, path, "before")
}

func TestEditCancelsWhileWaitingForLock(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "before")
	holder, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	arguments := jsontext.Value(`{"file_path": "file", "old_string": "before", "new_string": "after"}`)
	t.Run("caller cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		timer := time.AfterFunc(50*time.Millisecond, cancel)
		defer timer.Stop()
		defer cancel()
		if _, err := (Tool{Directory: directory}).Run(ctx, arguments); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		wantFile(t, path, "before")
	})
	t.Run("own timeout", func(t *testing.T) {
		if _, err := openLockedFor(t.Context(), path, 50*time.Millisecond); err != errFileBusy {
			t.Fatalf("got %v, want %v", err, errFileBusy)
		}
		wantFile(t, path, "before")
	})
}

func TestEditKeepsCRLF(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "one\r\ntwo\r\nthree\r\n")
	mustRun(t, directory, `{"file_path": "file", "old_string": "one\ntwo", "new_string": "1\n2"}`)
	wantFile(t, path, "1\r\n2\r\nthree\r\n")
}

func TestEditFindsLinesWithEitherLineEnd(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "a\nb\nc\nd\ne\r\nf\r\n")
	mustRun(t, directory, `{"file_path": "file", "old_string": "e\nf", "new_string": "e\ng"}`)
	mustRun(t, directory, `{"file_path": "file", "old_string": "a\nb", "new_string": "a\nx"}`)
	wantFile(t, path, "a\nx\nc\nd\ne\r\ng\r\n")
}

func TestEditRefusesUnclearRequests(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "same same")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "old_string": "same", "new_string": "x"}`), "2 times")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "old_string": "none", "new_string": "x"}`), "not found")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "old_string": "same", "new_string": "same"}`), "are the same")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "old_string": "same"}`), "required")
	wantFile(t, path, "same same")
	mustRun(t, directory, `{"file_path": "file", "old_string": "same", "new_string": "x", "replace_all": true}`)
	wantFile(t, path, "x x")
}

func TestEditRefusesToGrowWithoutLimit(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, strings.Repeat("a", 1<<20))
	arguments := `{"file_path": "file", "old_string": "a", "new_string": "` + strings.Repeat("b", 1<<20) + `", "replace_all": true}`
	wantContains(t, mustFail(t, directory, arguments), "32MB")
}

const parallelEdits = 100

func editMark(number int) string {
	return fmt.Sprintf(`{"file_path": "file", "old_string": "<%d>", "new_string": "done"}`, number)
}

func saveMarks(t *testing.T, directory string) string {
	var marks strings.Builder
	for number := range parallelEdits {
		fmt.Fprintf(&marks, "<%d>", number)
	}
	return save(t, directory, marks.String())
}

func TestEditLosesNothingInParallel(t *testing.T) {
	directory := t.TempDir()
	path := saveMarks(t, directory)
	var editors sync.WaitGroup
	for number := range parallelEdits {
		editors.Go(func() { mustRun(t, directory, editMark(number)) })
	}
	editors.Wait()
	wantFile(t, path, strings.Repeat("done", parallelEdits))
	wantOnlyFile(t, directory)
}

func TestEditLosesNothingAcrossProcesses(t *testing.T) {
	directory := t.TempDir()
	path := saveMarks(t, directory)
	var processes sync.WaitGroup
	for first := range 4 {
		processes.Go(func() { runEditProcess(t, directory, first) })
	}
	processes.Wait()
	wantFile(t, path, strings.Repeat("done", parallelEdits))
}

func runEditProcess(t *testing.T, directory string, first int) {
	command := exec.Command(os.Args[0], "-test.run=^TestEditProcess$")
	command.Env = append(os.Environ(), "EDIT_DIRECTORY="+directory, fmt.Sprint("EDIT_FIRST=", first))
	if output, err := command.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, output)
	}
}

func TestEditProcess(t *testing.T) {
	directory := os.Getenv("EDIT_DIRECTORY")
	if directory == "" {
		t.Skip("only runs inside TestEditLosesNothingAcrossProcesses")
	}
	var number int
	fmt.Sscan(os.Getenv("EDIT_FIRST"), &number)
	for ; number < parallelEdits; number += 4 {
		mustRun(t, directory, editMark(number))
	}
}

func TestEditNoticesOutsideChange(t *testing.T) {
	path := save(t, t.TempDir(), "old")
	file, err := openLocked(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	save(t, filepath.Dir(path), "changed outside")
	if err := replaceFile(file, "new"); err != errFileBusy {
		t.Fatalf("got %v", err)
	}
	wantFile(t, path, "changed outside")
	wantOnlyFile(t, filepath.Dir(path))
}

func TestEditDoesNotMixEncodings(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "\xb9\xae one")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "old_string": "one", "new_string": "하나"}`), "UTF-8")
	mustRun(t, directory, `{"file_path": "file", "old_string": "one", "new_string": "two"}`)
	wantFile(t, path, "\xb9\xae two")
}
