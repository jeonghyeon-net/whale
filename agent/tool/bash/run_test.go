package bash

import (
	"context"
	"encoding/json/jsontext"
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

func TestBashKeepsBackgroundProcessAfterSuccess(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	mustRun(t, directory, `{"command": "(sleep 0.5; echo done > alive) > /dev/null 2>&1 &"}`)
	time.Sleep(time.Second)
	wantContains(t, readAlive(t, directory), "done")
}

func TestBashCancelKillsStubbornAndDetachedChildren(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	tool, notices := newTool(t, directory)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		waitForAlive(t, directory)
		cancel()
	}()
	command := `{"command": "setsid bash -c 'trap \"\" TERM; ` + writeAlive + `' & sleep 30"}`
	if _, err := tool.Run(ctx, jsontext.Value(command)); err != context.Canceled {
		t.Fatalf("got %v", err)
	}
	wantStopped(t, directory)
	wantNoNotice(t, notices)
	wantText(t, tool.Jobs.List(), "(no background jobs)")
}

func TestBashDoesNotWaitForBackgroundProcess(t *testing.T) {
	t.Parallel()
	started := time.Now()
	wantContains(t, mustRun(t, "/", `{"command": "sleep 5 & echo started"}`), "started")
	if time.Since(started) > 4500*time.Millisecond {
		t.Fatal("waited for the background process")
	}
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
