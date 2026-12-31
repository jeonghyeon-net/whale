package glob

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDescribeRejectsDeadlineWithPartialOutput(t *testing.T) {
	failure := &exec.ExitError{ProcessState: &os.ProcessState{}}
	err := errors.Join(failure, context.DeadlineExceeded)
	text, got := describe([]byte("a.go\n"), "", err)
	if got == nil || !errors.Is(got, context.DeadlineExceeded) || text != "" {
		t.Fatalf("got text %q and error %v, want empty text and DeadlineExceeded", text, got)
	}
}

func TestDeadlineWithPartialOutputIsAnError(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "a.go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "rg"), []byte("#!/bin/sh\nprintf 'a.go\\n'\nexec sleep 5\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fake+string(os.PathListSeparator)+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	found, err := Tool{Directory: directory, MaxOutputBytes: 500}.Run(ctx, []byte(`{"pattern":"*.go"}`))
	if found != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %q and %v, want empty text and DeadlineExceeded", found, err)
	}
}
