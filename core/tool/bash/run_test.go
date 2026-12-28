package bash

import (
	"context"
	"encoding/json/jsontext"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBashReturnsOutputAndExitCode(t *testing.T) {
	t.Parallel()
	got := mustRun(t, t.TempDir(), `{"command": "echo out; echo err >&2; exit 3"}`)
	if got != "out\nerr\n[exit code: 3]" {
		t.Fatalf("got %q", got)
	}
	wantContains(t, mustRun(t, "/", `{"command": "pwd", "workdir": "usr"}`), "/usr")
	wantContains(t, mustRun(t, "/", `{"command": "true"}`), "(no output)")
	wantContains(t, mustRun(t, "/", `{"command": "kill -9 $$"}`), "[killed by signal: killed]")
}

func TestBashRefusesBadArguments(t *testing.T) {
	t.Parallel()
	wantContains(t, mustFail(t, "/", `{"command": " "}`), "required")
	wantContains(t, mustFail(t, "/", `{"command": "ls", "workdir": "/missing"}`), "no such file")
	wantContains(t, mustFail(t, "/", `{"command": `), "invalid arguments")
}

func TestBashDoesNotWaitForInput(t *testing.T) {
	t.Parallel()
	wantContains(t, mustRun(t, "/", `{"command": "cat; echo done"}`), "done")
}

func TestBashTimeoutKillsStubbornChildren(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	got := mustRun(t, directory, `{"command": "(trap '' TERM; while true; do date +%s%N > alive; sleep 0.05; done) & wait", "timeout_ms": 200}`)
	wantContains(t, got, "[timed out after 200ms]")
	before := readAlive(t, directory)
	time.Sleep(300 * time.Millisecond)
	if readAlive(t, directory) != before {
		t.Fatal("a child is still running")
	}
}

func TestBashTimeoutKillsDetachedChildren(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	mustRun(t, directory, `{"command": "setsid bash -c 'while true; do date +%s%N > alive; sleep 0.05; done' > /dev/null 2>&1 & sleep 5", "timeout_ms": 300}`)
	wantStopped(t, directory)
}

func TestBashKeepsBackgroundProcessAfterSuccess(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	mustRun(t, directory, `{"command": "(sleep 0.5; echo done > alive) > /dev/null 2>&1 &"}`)
	time.Sleep(time.Second)
	wantContains(t, readAlive(t, directory), "done")
}

func TestBashChildrenDieWithWhale(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	whale := exec.Command(os.Args[0], "-test.run=^TestWhaleProcess$")
	whale.Env = append(os.Environ(), "WHALE_DIRECTORY="+directory)
	if err := whale.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	readAlive(t, directory)
	whale.Process.Kill()
	whale.Wait()
	time.Sleep(300 * time.Millisecond)
	wantStopped(t, directory)
}

func TestWhaleProcess(t *testing.T) {
	directory := os.Getenv("WHALE_DIRECTORY")
	if directory == "" {
		t.Skip("only runs inside TestBashChildrenDieWithWhale")
	}
	mustRun(t, directory, `{"command": "setsid bash -c 'while true; do date +%s%N > alive; sleep 0.05; done' & sleep 30"}`)
}

func wantStopped(t *testing.T, directory string) {
	t.Helper()
	before := readAlive(t, directory)
	time.Sleep(300 * time.Millisecond)
	if readAlive(t, directory) != before {
		t.Fatal("a child is still running")
	}
}

func readAlive(t *testing.T, directory string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(directory, "alive"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestBashDoesNotWaitForBackgroundProcess(t *testing.T) {
	t.Parallel()
	started := time.Now()
	wantContains(t, mustRun(t, "/", `{"command": "sleep 5 & echo started"}`), "started")
	if time.Since(started) > 4500*time.Millisecond {
		t.Fatal("waited for the background process")
	}
}

func TestBashStopsWhenCanceled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err := Tool{Directory: "/"}.Run(ctx, jsontext.Value(`{"command": "sleep 5"}`))
	if err != context.DeadlineExceeded {
		t.Fatalf("got %v", err)
	}
}

func TestBashSavesLongOutput(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	got := mustRun(t, "/", `{"command": "seq 1 100000"}`)
	wantContains(t, got, "\n99999\n100000")
	_, rest, _ := strings.Cut(got, "Full output: ")
	path, _, _ := strings.Cut(rest, "]")
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(saved), "1\n2\n") || strings.Count(string(saved), "\n") != 100000 {
		t.Fatalf("saved file is incomplete: %d bytes", len(saved))
	}
}

func TestBashSurvivesEndlessOutput(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	got := mustRun(t, "/", `{"command": "yes", "timeout_ms": 1000}`)
	wantContains(t, got, "The first 16MB: ")
	if len(got) > maxShownBytes+500 {
		t.Fatalf("returned %d bytes", len(got))
	}
	_, rest, _ := strings.Cut(got, "The first 16MB: ")
	path, _, _ := strings.Cut(rest, "]")
	info, err := os.Stat(path)
	if err != nil || info.Size() > maxSavedBytes {
		t.Fatalf("saved %v, error %v", info, err)
	}
}

func TestBashDoesNotPromiseUnsavedOutput(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/dev/null")
	t.Setenv("HOME", "/dev/null")
	got := mustRun(t, "/", `{"command": "seq 1 100000"}`)
	wantContains(t, got, "[output cut; only the end is shown]\n")
	wantContains(t, got, "\n100000")
}

func TestBashKeepsLimitedOutputFiles(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	for range maxOutputFiles + 20 {
		createEmptyOutputFile(t)
	}
	files, err := os.ReadDir(filepath.Join(cache, "whale", "bash_output"))
	if err != nil || len(files) > maxOutputFiles {
		t.Fatalf("%d files, error %v", len(files), err)
	}
}

func createEmptyOutputFile(t *testing.T) {
	t.Helper()
	file, err := createOutputFile()
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
}

func TestBashRunsInParallel(t *testing.T) {
	t.Parallel()
	started := time.Now()
	var commands sync.WaitGroup
	for range 100 {
		commands.Go(func() { wantContains(t, mustRun(t, "/", `{"command": "sleep 0.5; echo ok"}`), "ok") })
	}
	commands.Wait()
	if time.Since(started) > 10*time.Second {
		t.Fatalf("took %s", time.Since(started))
	}
}
