package write

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestWriteCreatesDirectories(t *testing.T) {
	directory := t.TempDir()
	mustRun(t, directory, `{"file_path": "a/b/file", "content": "hello"}`)
	wantFile(t, filepath.Join(directory, "a/b/file"), "hello")
	wantOnlyFile(t, filepath.Join(directory, "a/b"))
}

func TestWriteKeepsModeAndLink(t *testing.T) {
	directory, links := t.TempDir(), t.TempDir()
	path := save(t, directory, "old")
	if err := os.Symlink(path, filepath.Join(links, "link")); err != nil {
		t.Fatal(err)
	}
	mustRun(t, links, `{"file_path": "link", "content": ""}`)
	wantFile(t, path, "")
	wantOnlyFile(t, directory)
	info, err := os.Lstat(path)
	if err != nil || info.Mode() != 0o640 {
		t.Fatalf("mode is %v, error is %v", info.Mode(), err)
	}
}

func TestWriteCreatesTheTargetOfALink(t *testing.T) {
	directory := t.TempDir()
	if err := os.Symlink("real", filepath.Join(directory, "file")); err != nil {
		t.Fatal(err)
	}
	mustRun(t, directory, `{"file_path": "file", "content": "hello"}`)
	wantFile(t, filepath.Join(directory, "real"), "hello")
}

func TestWriteRefusesBadTargets(t *testing.T) {
	directory := t.TempDir()
	mustFail(t, directory, `{"file_path": "file"}`)
	mustFail(t, directory, `{"file_path": ".", "content": ""}`)
	mustFail(t, directory, `{"file_path": "/dev/null/file", "content": ""}`)
}

func TestWriteNeverLeavesPartialFile(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, strings.Repeat("0", 1<<20))
	var writers sync.WaitGroup
	for digit := range 10 {
		arguments := fmt.Sprintf(`{"file_path": "file", "content": "%s"}`, strings.Repeat(fmt.Sprint(digit), 1<<20))
		writers.Go(func() { mustRun(t, directory, arguments) })
	}
	stopped := make(chan struct{})
	go func() { writers.Wait(); close(stopped) }()
	for !isClosed(stopped) {
		wantOneRepeatedByte(t, path)
	}
	wantOnlyFile(t, directory)
}

func isClosed(channel chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}

func wantOneRepeatedByte(t *testing.T, path string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(content), string(content[:1])) != 1<<20 {
		t.Fatal("a partial file was visible")
	}
}

func TestWriteGivesUpOnStuckLock(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	holder, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if _, err := openLockedFor(t.Context(), path, 50*time.Millisecond); err != errFileBusy {
		t.Fatalf("got %v", err)
	}
	wantFile(t, path, "old")
}

func TestWriteCancelsWhileWaitingForLock(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	holder, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	arguments := jsontext.Value(`{"file_path": "file", "content": "new"}`)
	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		timer := time.AfterFunc(50*time.Millisecond, cancel)
		defer timer.Stop()
		defer cancel()
		if _, err := (Tool{Directory: directory}).Run(ctx, arguments); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		wantFile(t, path, "old")
	})
	t.Run("deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		if _, err := (Tool{Directory: directory}).Run(ctx, arguments); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v, want context.DeadlineExceeded", err)
		}
		wantFile(t, path, "old")
	})
	t.Run("cause", func(t *testing.T) {
		cause := errors.New("caller stopped waiting")
		ctx, cancel := context.WithCancelCause(t.Context())
		timer := time.AfterFunc(50*time.Millisecond, func() { cancel(cause) })
		defer timer.Stop()
		defer cancel(nil)
		if _, err := (Tool{Directory: directory}).Run(ctx, arguments); !errors.Is(err, cause) {
			t.Fatalf("got %v, want %v", err, cause)
		}
		wantFile(t, path, "old")
	})
}

func TestWriteRefusesCanceledContext(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Tool{Directory: directory}.Run(ctx, jsontext.Value(`{"file_path": "file", "content": "new"}`))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	wantFile(t, path, "old")
}

func TestTemporaryFileIsInvisible(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux has unnamed files")
	}
	directory := t.TempDir()
	temporary, err := newTemporaryFile(filepath.Join(directory, "temporary"))
	if err != nil {
		t.Fatal(err)
	}
	defer temporary.discard()
	if temporary.hasName {
		t.Skip("this filesystem has no unnamed temporary files")
	}
	if err := temporary.fill("half written"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 0 {
		t.Fatalf("visible files %v, error %v", entries, err)
	}
}

func TestWriteCleansUpAfterCrash(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	if err := os.WriteFile(replacementPath(path), []byte("left by a crash"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, directory, `{"file_path": "file", "content": "new"}`)
	wantFile(t, path, "new")
	wantOnlyFile(t, directory)
}

func TestCreateDoesNotReplaceExistingFile(t *testing.T) {
	directory := t.TempDir()
	path := save(t, directory, "old")
	if err := createFile(path, "new"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v", err)
	}
	wantFile(t, path, "old")
	wantOnlyFile(t, directory)
}

func TestWriteFollowsALinkFromItsRealFolder(t *testing.T) {
	directory := t.TempDir()
	err := errors.Join(os.MkdirAll(filepath.Join(directory, "real/deep"), 0o700),
		os.Symlink("real/deep", filepath.Join(directory, "folder")), os.Symlink("../new", filepath.Join(directory, "real/deep/link")))
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, directory, `{"file_path": "folder/link", "content": "hello"}`)
	wantFile(t, filepath.Join(directory, "real/new"), "hello")
}
