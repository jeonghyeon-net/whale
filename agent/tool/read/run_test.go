package read

import (
	"context"
	"encoding/json/jsontext"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unicode/utf8"
)

func TestReadNumbersLines(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, "one\r\ntwo\n\nfour")
	got := mustRun(t, directory, `{"file_path": "file"}`)
	want := "1: one\n2: two\n3: \n4: four\n\n(End of file, 4 lines)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReadContinuesFromOffset(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, "one\ntwo\nthree\nfour\n")
	first := mustRun(t, directory, `{"file_path": "file", "limit": 2}`)
	wantContains(t, first, "2: two\n\n(More lines follow. Use offset=3")
	second := mustRun(t, directory, `{"file_path": "file", "offset": 3, "limit": 2}`)
	wantContains(t, second, "3: three\n4: four\n\n(End of file, 4 lines)")
}

func TestReadEmptyFile(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, "")
	wantContains(t, mustRun(t, directory, `{"file_path": "file"}`), "0 lines")
	wantContains(t, mustFail(t, directory, `{"file_path": "file", "offset": 2}`), "past the end")
}

func TestReadStaysSmallOnHugeInput(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, strings.Repeat("가", 5<<20)+"\nnext\n"+strings.Repeat("line of text\n", 1<<20))
	got := mustRun(t, directory, `{"file_path": "file", "limit": 1000000}`)
	wantContains(t, got, "(Line 1 is cut after 49995 bytes. Read its rest with bash: sed -n 1p FILE | tail -c +49996. Use offset=2 to continue after it.)")
	if len(got) > 51_000 || !utf8.ValidString(got) {
		t.Fatalf("returned %d bytes", len(got))
	}
	rest := mustRun(t, directory, `{"file_path": "file", "offset": 2}`)
	wantContains(t, rest, "2: next\n3: line of text\n")
	wantContains(t, rest, "line of text\n\n(More lines follow. Use offset=")
	if len(rest) > 51_000 {
		t.Fatalf("returned %d bytes", len(rest))
	}
}

func TestReadRefusesWhatIsNotText(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, "a\x00b")
	wantContains(t, mustFail(t, directory, `{"file_path": "file"}`), "binary")
	wantContains(t, mustFail(t, directory, `{"file_path": "."}`), "not a regular file")
	wantContains(t, mustFail(t, directory, `{"file_path": "/dev/zero"}`), "not a regular file")
	wantContains(t, mustFail(t, directory, `{"file_path": "missing"}`), "no such file")
	wantContains(t, mustFail(t, directory, `{}`), "required")
}

func TestReadDoesNotHangOnPipe(t *testing.T) {
	directory := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(directory, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantContains(t, mustFail(t, directory, `{"file_path": "pipe"}`), "not a regular file")
}

func TestReadStopsWhenCanceled(t *testing.T) {
	directory := t.TempDir()
	save(t, directory, "one\n")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Tool{Directory: directory}.Run(ctx, jsontext.Value(`{"file_path": "file"}`))
	if err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}
