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
