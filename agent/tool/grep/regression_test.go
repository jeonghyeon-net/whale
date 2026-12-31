package grep

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func installFakeRipgrep(t *testing.T, script string) string {
	t.Helper()
	directory := t.TempDir()
	path := filepath.Join(directory, "rg")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	return directory
}

func TestDescribeRejectsDeadlineWithPartialOutput(t *testing.T) {
	failure := &exec.ExitError{ProcessState: &os.ProcessState{}}
	err := errors.Join(failure, context.DeadlineExceeded)
	text, got := describe([]byte("a.go:1:match\n"), "", err)
	if got == nil || !errors.Is(got, context.DeadlineExceeded) || text != "" {
		t.Fatalf("got text %q and error %v, want empty text and DeadlineExceeded", text, got)
	}
}

func TestDeadlineWithPartialOutputIsAnError(t *testing.T) {
	directory := installFakeRipgrep(t, "printf 'a.go:1:match\\n'\nexec sleep 5\n")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	found, err := Tool{Directory: directory, MaxOutputBytes: 500}.search(ctx, "--regexp=x")
	if found != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %q and %v, want empty text and DeadlineExceeded", found, err)
	}
}

type expiringContext struct {
	expired atomic.Bool
}

func (*expiringContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (*expiringContext) Done() <-chan struct{}       { return nil }
func (c *expiringContext) Err() error {
	if c.expired.Load() {
		return context.DeadlineExceeded
	}
	return nil
}
func (*expiringContext) Value(any) any { return nil }

func TestCutDoesNotHideDeadline(t *testing.T) {
	directory := installFakeRipgrep(t, "printf 'aaaaaaaaaa\\n'\nsleep 0.1\nprintf 'bbbbbbbbbb\\ncccccccccc\\n'\nexec sleep 5\n")
	ctx := &expiringContext{}
	go func() {
		time.Sleep(50 * time.Millisecond)
		ctx.expired.Store(true)
	}()
	found, err := Tool{Directory: directory, MaxOutputBytes: 15}.search(ctx, "--regexp=x")
	if found != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %q and %v, want empty text and DeadlineExceeded", found, err)
	}
}
