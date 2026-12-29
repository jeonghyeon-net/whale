package agent

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestReloadReadsTheServersAgain(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	settings := `{"mcpServers": {"missing": {"command": "/nowhere/server"}}}`
	if err := os.WriteFile(filepath.Join(options.Directory, ".mcp.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	err := lead.ReloadMCPServers()
	if err == nil || !strings.Contains(err.Error(), "missing") || len(lead.Problems()) != 1 {
		t.Fatalf("got %v, %v", err, lead.Problems())
	}
	send(t, lead, "still answers")
}

func TestReloadWaitsForEveryoneToFinish(t *testing.T) {
	options, _ := testOptions(t, {
		{"delegate", use("subagent", `{"description":"wait","prompt":"hang here"}`)},
		{"hang", hang},
		{"", say("ok")},
	})
	lead := mustStart(t, options)
	send(t, lead, "delegate")
	eventually(t, lead.team.isAnyMemberBusy)
	if err := lead.ReloadMCPServers(); !errors.Is(err, loop.ErrRunning) {
		t.Fatalf("with a working subagent got %v", err)
	}
	if err := (agents{lead}).Interrupt("agent-1"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return lead.ReloadMCPServers() == nil })
	lead.Send({Text: "hang"})
	if err := lead.ReloadMCPServers(); !errors.Is(err, loop.ErrRunning) {
		t.Fatalf("during a turn got %v", err)
	}
	lead.Interrupt()
}

func TestReloadAndOtherChangesTakeTurns(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	var changes sync.WaitGroup
	for range 10 {
		changes.Go(func() { wantIdleOrDone(t, lead.ReloadMCPServers()) })
		changes.Go(func() { wantIdleOrDone(t, lead.ChangeModel(t.Context(), options.Route)) })
		changes.Go(func() { lead.DescribeAgents() })
		changes.Go(func() { lead.Send({Text: "hello"}) })
	}
	changes.Wait()
}

func wantIdleOrDone(t *testing.T, err error) {
	t.Helper()
	if err != nil && !errors.Is(err, loop.ErrRunning) {
		t.Error(err)
	}
}

func TestReloadAfterSigningInAgain(t *testing.T) {
	options, seen := testOptions(t, {
		{"start", use("subagent", `{"description":"d","name":"helper","prompt":"work","provider":"other","model":"small"}`)},
		{"again", use("send_message", `{"agent":"helper","message":"more"}`)},
		{"", sayAbout(lastText)},
	})
	other := fakeProvider{"small": fakeModel{{"", say("small ok")}}}
	options.Providers["other"] = other
	lead := mustStart(t, options)
	send(t, lead, "start")
	eventually(t, func() bool { return seen.has("helper finished") && !lead.IsAnyoneBusy() })
	lead.AddProvider("other", other)
	lead.AddProvider("test", options.Providers["test"])
	eventually(t, func() bool { return lead.ReloadMCPServers() == nil })
	send(t, lead, "again")
}

func TestReloadAndSignInTakeTurns(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	var changes sync.WaitGroup
	for range 4 {
		changes.Go(func() { signInOften(lead, options) })
		changes.Go(func() { reloadOften(lead) })
	}
	changes.Wait()
}

func signInOften(lead *Agent, options Options) {
	for range 500 {
		lead.AddProvider("test", options.Providers["test"])
	}
}

func reloadOften(lead *Agent) {
	for range 500 {
		lead.ReloadMCPServers()
	}
}

func TestAStoppedGoalStartsNoRound(t *testing.T) {
	stopped := Goal{Objective: "objective", Phase: goalPaused}
	if err := stopped.startRound(); err != errGoalStopped || stopped.RoundsStarted != 0 {
		t.Fatalf("got %v, %+v", err, stopped)
	}
}

func TestResumeWithABrokenGoal(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	send(t, lead, "hello")
	path, goalPath := lead.SessionPath(), lead.session.GoalPath()
	if err := errors.Join(lead.Close(), os.WriteFile(goalPath, nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	resumed, err := Resume(t.Context(), path, options)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	if len(resumed.Problems()) != 1 || resumed.Goal() != (Goal{}) {
		t.Fatalf("got %v, %+v", resumed.Problems(), resumed.Goal())
	}
}
