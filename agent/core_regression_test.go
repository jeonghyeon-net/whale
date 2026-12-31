package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/mcp"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent_fork"
)

func TestTeamCloseWaitsForTrackedTasks(t *testing.T) {
	team := newTeam(Options{Home: t.TempDir(), Directory: t.TempDir()})
	team.servers = &mcp.Servers{}

	started := make(chan struct{})
	release := make(chan struct{})
	if !team.goTask(func() {
		close(started)
		<-release
	}) {
		t.Fatal("a new team refused to start a task")
	}
	<-started

	closed := make(chan error, 1)
	go func() { closed <- team.close() }()
	select {
	case err := <-closed:
		t.Fatalf("team closed while a tracked task was running: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("team did not finish closing after its task ended")
	}
	if team.goTask(func() { t.Error("a closed team started a task") }) {
		t.Fatal("a closed team accepted a new task")
	}
}

func TestSubagentStartAndForkRejectCanceledContext(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := (subagents{lead}).Start(ctx, subagent.Task{Description: "d", Prompt: "p"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Start with a canceled context returned %v", err)
	}
	if _, err := (subagents{lead}).Fork(ctx, subagent_fork.Task{Description: "d", Prompt: "p"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Fork with a canceled context returned %v", err)
	}
	lead.team.mutex.Lock()
	created := len(lead.team.members)
	lead.team.mutex.Unlock()
	if created != 0 {
		t.Fatalf("canceled calls created %d subagents", created)
	}
}

func TestModelChangeCallbackCanUseTeam(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead, err := Start(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	current := lead.currentModel()
	done := make(chan error, 1)
	go func() {
		done <- lead.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) {
			lead.DescribeAgents()
			return current, lead.tools(current), nil
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("model change: %v", err)
		}
	case <-time.After(2 * time.Second):
		// Do not close lead: an implementation that holds the loop mutex
		// across the callback would stay blocked forever.
		t.Fatal("model change callback deadlocked with team queries")
	}
	if err := lead.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCloseJoinsTeamErrors(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	sentinel := errors.New("closing a sleeping subagent failed")
	lead.team.mutex.Lock()
	lead.team.closeErrors = append(lead.team.closeErrors, sentinel)
	lead.team.mutex.Unlock()
	if err := lead.Close(); !errors.Is(err, sentinel) {
		t.Fatalf("Close returned %v, want %v", err, sentinel)
	}
}

func TestContinueGoalKeepsGoalStartingThroughNotify(t *testing.T) {
	options, _ := testOptions(t, {{"", say("done")}})
	lead := mustStart(t, options)
	if _, err := lead.team.goal.change(func(g *Goal) error { return g.start("objective", 0) }); err != nil {
		t.Fatal(err)
	}
	current := lead.currentModel()
	changeStarted := make(chan struct{})
	releaseChange := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseChange) }) }
	defer release()
	changeDone := make(chan error, 1)
	go func() {
		changeDone <- lead.loop.ChangeModel(func() (loop.Model, []loop.Tool, error) {
			close(changeStarted)
			<-releaseChange
			return current, lead.tools(current), nil
		})
	}()
	<-changeStarted

	firstDone := make(chan struct{})
	go func() {
		lead.team.continueGoal()
		close(firstDone)
	}()
	eventually(t, func() bool { return lead.team.goal.read().RoundsStarted == 1 })
	time.Sleep(20 * time.Millisecond)
	select {
	case <-firstDone:
		t.Fatal("the first round returned before the model change ended")
	default:
	}

	secondDone := make(chan struct{})
	go func() {
		lead.team.continueGoal()
		close(secondDone)
	}()
	secondQuick := false
	select {
	case <-secondDone:
		secondQuick = true
	case <-time.After(time.Second):
	}
	rounds := lead.team.goal.read().RoundsStarted
	lead.team.goal.pause()
	release()
	if err := <-changeDone; err != nil {
		t.Fatalf("model change: %v", err)
	}
	<-firstDone
	if !secondQuick {
		<-secondDone
	}
	if err := lead.Wait(t.Context()); err != nil {
		t.Fatalf("waiting for the round: %v", err)
	}
	if !secondQuick || rounds != 1 {
		t.Fatalf("second continueGoal returned quickly=%v, rounds started=%d", secondQuick, rounds)
	}
}

func TestSystemPromptKeepsModelBracesInDirectory(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	options.Directory = filepath.Join(t.TempDir(), "{model}")
	if err := os.MkdirAll(options.Directory, 0o700); err != nil {
		t.Fatal(err)
	}
	lead := mustStart(t, options)
	system := lead.currentModel().setup.System
	expectContains(t, system, strconv.Quote(options.Directory))
	corrupted := strconv.Quote(filepath.Join(filepath.Dir(options.Directory), "fake"))
	if strings.Contains(system, corrupted) {
		t.Fatalf("system prompt replaced {model} inside the directory: %s", system)
	}
}

func TestWaitServersHonorsCanceledContext(t *testing.T) {
	team := newTeam(Options{Home: t.TempDir(), Directory: t.TempDir()})
	team.serversLoaded = make(chan struct{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := team.waitServers(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("waitServers returned %v", err)
	}
}

func TestStartCancellationStopsMCPServersPromptly(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	settings := `{"mcpServers":{"silent":{"command":"/bin/sh","args":["-c","echo $$ > silent.pid; exec sleep 5"],"startupTimeoutMs":5000}}}`
	mustWrite(t, filepath.Join(options.Directory, ".mcp.json"), settings)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		lead, err := Start(ctx, options)
		if lead != nil {
			if closeErr := lead.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}
		done <- err
	}()
	marker := filepath.Join(options.Directory, "silent.pid")
	eventually(t, func() bool {
		_, err := os.Stat(marker)
		return err == nil
	})
	started := time.Now()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Start returned %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start waited for the MCP startup timeout after cancellation")
	}
	if took := time.Since(started); took > time.Second {
		t.Fatalf("cancellation took %s", took)
	}
	content, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
	})
}
