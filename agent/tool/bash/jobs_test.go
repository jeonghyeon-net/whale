package bash

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJobReturnsAtOnceAndNotifiesOnce(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, t.TempDir())
	id := tool.mustStart(t, `sleep 0.2; echo out; echo err >&2; exit 3\n# second line`)
	wantText(t, tool.mustRead(t, id, 0), "(no new output)\n[status: running]")
	label := "sleep 0.2; echo out; echo err >&2; exit 3…"
	wantText(t, tool.Jobs.List(), id+" [bash] running — "+label)
	wantText(t, <-notices, "background job "+id+" (bash: "+label+") finished [status: completed, exit code: 3]. Output:\nout\nerr")
	wantText(t, tool.mustRead(t, id, time.Minute), "(no new output)\n[status: completed, exit code: 3]")
	wantNoNotice(t, notices)
}

func TestJobNoticeLeavesLongOutputForJobOutput(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	silent := tool.mustStart(t, "true")
	wantText(t, <-notices, "background job "+silent+" (bash: true) finished [status: completed, exit code: 0]. No new output.")
	long := tool.mustStart(t, "seq 1 1000")
	wantText(t, <-notices, "background job "+long+" (bash: seq 1 1000) finished [status: completed, exit code: 0]. Read its output with job_output.")
	got := tool.mustRead(t, long, 0)
	if !strings.HasPrefix(got, "1\n2\n") || !strings.HasSuffix(got, "\n1000\n[status: completed, exit code: 0]") {
		t.Fatalf("got %.300q", got)
	}
}

func TestJobOutputShowsOnlyWhatIsNew(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	tool, notices := newTool(t, directory)
	id := tool.mustStart(t, "echo one; until [ -e go ]; do sleep 0.02; done; echo two")
	first := tool.mustRead(t, id, 200*time.Millisecond)
	wantText(t, first, "one\n[status: running]")
	time.AfterFunc(100*time.Millisecond, func() { os.WriteFile(filepath.Join(directory, "go"), nil, 0o600) })
	wantText(t, tool.mustRead(t, id, time.Minute), "two\n[status: completed, exit code: 0]")
	wantNoNotice(t, notices)
}

func TestForegroundCommandMovesToBackgroundOnTimeout(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	got := tool.mustRun(t, `{"command": "echo before; sleep 0.6; echo after", "timeout_ms": 300}`)
	id, found := strings.CutPrefix(got, "before\n[still running after 300ms; moved to background job ")
	if !found {
		t.Fatalf("got %q", got)
	}
	id = strings.TrimSuffix(id, "]")
	wantContains(t, tool.Jobs.List(), id+" [bash] running")
	wantContains(t, <-notices, id+" (bash: echo before; sleep 0.6; echo after) finished [status: completed, exit code: 0]. Output:\nafter")
}

func TestJobSurvivesACanceledTurn(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	ctx, cancel := context.WithCancel(t.Context())
	if _, err := tool.Run(ctx, jsontext.Value(`{"command": "sleep 0.3; echo alive", "run_in_background": true}`)); err != nil {
		t.Fatal(err)
	}
	cancel()
	wantContains(t, <-notices, "alive")
	if _, err := tool.Run(ctx, jsontext.Value(`{"command": "echo no", "run_in_background": true}`)); err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}

func TestJobKillStopsDetachedChildren(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	tool, notices := newTool(t, directory)
	id := tool.mustStart(t, "setsid bash -c '"+writeAlive+"' > /dev/null 2>&1 & sleep 30")
	waitForAlive(t, directory)
	got, err := tool.Jobs.Kill(id, "not needed")
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, got, "requested cancellation of job "+id)
	wantContains(t, tool.Jobs.List(), id+" [bash] stopping")
	wantText(t, tool.mustRead(t, id, time.Minute), "(no new output)\n[status: killed, signal: terminated; not needed]")
	wantStopped(t, directory)
	got, _ = tool.Jobs.Kill(id, "")
	wantText(t, got, "job "+id+" had already finished [status: killed, signal: terminated; not needed]")
	wantNoNotice(t, notices)
}

func TestJobsHaveNoLimit(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	for range 60 {
		tool.mustStart(t, "sleep 0.3; echo ok")
	}
	if !tool.Jobs.AreRunning() {
		t.Fatal("no job is running")
	}
	for range 60 {
		wantContains(t, <-notices, "Output:\nok")
	}
	time.Sleep(20 * time.Millisecond)
	if tool.Jobs.AreRunning() {
		t.Fatal("a job is still running")
	}
}

func TestJobErrors(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	_, err := tool.Run(t.Context(), jsontext.Value(`{"command": "ls", "workdir": "/missing", "run_in_background": true}`))
	wantContains(t, fmt.Sprint(err), "no such file")
	wantText(t, tool.Jobs.List(), "(no background jobs)")
	_, err = tool.Jobs.Output(t.Context(), "bash-0", 0)
	wantText(t, fmt.Sprint(err), "unknown job bash-0")
	_, err = tool.Jobs.Kill("bash-0", "")
	wantText(t, fmt.Sprint(err), "unknown job bash-0")
	wantNoNotice(t, notices)
}

func TestStopWaitingEndsWaitsOnce(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	id, other := tool.mustStart(t, "sleep 1"), tool.mustStart(t, "sleep 1")
	time.AfterFunc(100*time.Millisecond, tool.Jobs.StopWaiting)
	started := time.Now()
	wantText(t, tool.mustRead(t, id, time.Minute), "(no new output)\n[status: running, user steered]")
	wantText(t, tool.mustRead(t, other, time.Minute), "(no new output)\n[status: running, user steered]")
	if time.Since(started) > 800*time.Millisecond {
		t.Fatalf("waited %s", time.Since(started))
	}
	wantText(t, tool.mustRead(t, id, 50*time.Millisecond), "(no new output)\n[status: running]")
	wantText(t, tool.mustRead(t, id, time.Minute), "(no new output)\n[status: completed, exit code: 0]")
	wantContains(t, <-notices, other)
}

func TestCloseLeavesNothingBehind(t *testing.T) {
	t.Parallel()
	background, foreground := t.TempDir(), t.TempDir()
	tool, notices := newTool(t, background)
	tool.mustStart(t, "setsid bash -c '"+writeAlive+"' & sleep 30")
	finished := make(chan string)
	go func() {
		text, _ := tool.Run(t.Context(), jsontext.Value(`{"command": "`+writeAlive+`", "workdir": "`+foreground+`"}`))
		finished <- text
	}()
	waitForAlive(t, background)
	waitForAlive(t, foreground)
	tool.Jobs.Close()
	wantContains(t, <-finished, "[killed by signal: terminated]")
	wantStopped(t, background)
	wantStopped(t, foreground)
	wantNoNotice(t, notices)
	_, err := tool.Run(t.Context(), jsontext.Value(`{"command": "true"}`))
	if err != errClosed {
		t.Fatalf("got %v", err)
	}
}

func TestJobTellsAboutProcessLeftBehind(t *testing.T) {
	t.Parallel()
	tool, notices := newTool(t, "/")
	tool.mustStart(t, "sleep 5 & echo started")
	wantContains(t, <-notices, "[status: completed, "+leftProcess+"]. Output:\nstarted")
}

func TestListKeepsRunningJobsWhenItIsLong(t *testing.T) {
	t.Parallel()
	jobs := jobsFor(make(heard, 200), 1000)
	defer jobs.Close()
	tool := Tool{Directory: "/", Jobs: jobs}
	running := tool.mustStart(t, "sleep 30")
	oldest := tool.mustStart(t, "true")
	for range 50 {
		tool.mustRead(t, tool.mustStart(t, "true"), time.Minute)
	}
	list := jobs.List()
	wantContains(t, list, "[the oldest finished jobs are not shown]\nbash-")
	wantContains(t, list, running)
	if len(list) > 1050 || strings.Contains(list, oldest) {
		t.Fatalf("got %q", list)
	}
	wantText(t, tool.mustRead(t, oldest, 0), "(no new output)\n[status: completed, exit code: 0]")
}

func TestListAllocationsStayBoundedWithLongHistory(t *testing.T) {
	jobs := jobsFor(make(heard), 256)
	defer jobs.Close()
	jobs.keep(&job{id: "active", outcome: {status: running}})
	for i := range 10_000 {
		jobs.keep(&job{id: fmt.Sprintf("done-%04d", i), outcome: {status: completed}})
	}
	var list string
	allocs := testing.AllocsPerRun(5, func() { list = jobs.List() })
	wantContains(t, list, "done-9999 [bash] completed — \nactive [bash] running")
	if allocs > 200 {
		t.Fatalf("%.0f allocations for a 256-byte listing", allocs)
	}
}
