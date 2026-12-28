package agent

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestBackgroundJobWakesTheAgentWhenItEnds(t *testing.T) {
	options, seen := testOptions(t, {
		{"first task", use("bash", `{"description":"wait","command":"sleep 0.2; echo finished-work","run_in_background":true}`)},
		{"started background job", say("waiting for it")},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "first task"})
	eventually(t, func() bool { return seen.has("waiting for it") && seen.has("finished-work") })
}

func TestSubagentsReportToTheLead(t *testing.T) {
	options, seen := testOptions(t, {
		{"first task", use("subagent", `{"description":"count","prompt":"count the files"}`)},
		{"count the files", say("there are 7 files")},
		{"started subagent", say("delegated")},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "first task"})
	eventually(t, func() bool { return seen.has("agent-1 finished") && seen.has("there are 7 files") })
	eventually(t, func() bool { return countAwake(lead.team) == 0 })
}

func countAwake(t *team) int {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return len(t.awakeMembers())
}

func TestForkKnowsTheConversationAndAFreshSubagentDoesNot(t *testing.T) {
	expectSubagentSees(t, forkedSubagent, "it starts with: the secret is 42")
	expectSubagentSees(t, freshSubagent, "it starts with: <system-reminder>\nYou are a subagent")
}

func expectSubagentSees(t *testing.T, kind subagentKind, wanted string) {
	t.Helper()
	options, seen := testOptions(t, {
		{"Background subagent", sayAbout(lastText)},
		{"the secret is 42", say("noted")},
		{"hand it over", use(session.ToolName(kind), `{"description":"ask","prompt":"what did you hear"}`)},
		{"what did you hear", sayAbout(func(request loop.Request) string { return "it starts with: " + firstText(request) })},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "the secret is 42"})
	lead.Wait(t.Context())
	lead.Send({Text: "hand it over"})
	eventually(t, func() bool { return seen.has(wanted) })
}

func TestASleepingSubagentContinuesItsConversation(t *testing.T) {
	options, seen := testOptions(t, {
		{"start", use("subagent", `{"description":"d","name":"helper","prompt":"remember 7"}`)},
		{"again", use("send_message", `{"agent":"helper","message":"what was it"}`)},
		{"what was it", sayAbout(func(request loop.Request) string { return "it was in: " + firstText(request) })},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "start"})
	eventually(t, func() bool { return seen.has("helper finished") && countAwake(lead.team) == 0 })
	lead.Send({Text: "again"})
	eventually(t, func() bool { return seen.has("remember 7") && seen.has("it was in") })
}

func TestManySubagentsButOnlyOneLevel(t *testing.T) {
	options, _ := testOptions(t, {{"", hang}})
	lead := mustStart(t, options)
	fresh := subagents{parent: lead, kind: freshSubagent}
	for range 50 {
		mustSpawn(t, fresh, "")
	}
	child := subagents{parent: lead.team.members[0].awake, kind: freshSubagent}
	if _, err := child.Start(t.Context(), "", "d", "p"); err == nil || !strings.Contains(err.Error(), "depth") {
		t.Errorf("a subagent of a subagent got %v", err)
	}
	if listed := (agents{lead}).List(); !strings.Contains(listed, "agent-50 [running] — d") {
		t.Errorf("got %s", listed)
	}
}

func mustSpawn(t *testing.T, from subagents, name string) {
	t.Helper()
	if _, err := from.Start(t.Context(), name, "d", "p"); err != nil {
		t.Fatal(err)
	}
}

func TestResumeContinuesTheConversation(t *testing.T) {
	options, seen := testOptions(t, {{"", sayAbout(func(request loop.Request) string {
		return fmt.Sprint(len(request.Context.Messages), " messages, first: ", firstText(request))
	})}})
	first := mustStart(t, options)
	first.Send({Text: "hello"})
	first.Wait(t.Context())
	path := first.SessionPath()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Resume(path, options)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	second.Send({Text: "and now"})
	eventually(t, func() bool { return seen.has("4 messages, first: hello") })
}

func TestCloseWhileEverythingIsBusy(t *testing.T) {
	options, _ := testOptions(t, {
		{"first task", use("bash", `{"description":"d","command":"sleep 100","run_in_background":true}`)},
		{"", use("send_message", `{"agent":"lead","message":"more"}`)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "first task"})
	for range 8 {
		mustSpawn(t, subagents{parent: lead, kind: freshSubagent}, "")
	}
	lead.Close()
}

func TestSystemPromptHoldsEverything(t *testing.T) {
	options, _ := testOptions(t, nil)
	mustWrite(t, filepath.Join(options.Directory, "AGENTS.md"), "always answer in haiku")
	mustWrite(t, filepath.Join(options.Home, ".whale/skills/deploy/SKILL.md"), "---\nname: deploy\ndescription: ship it\n---\nsteps")
	mustWrite(t, filepath.Join(options.Home, ".whale/memory/MEMORY.md"), "- [Port](port.md): the port is 8123")
	lead := mustStart(t, options)
	for _, wanted := range []string{"powered by the fake model", options.Directory, "always answer in haiku", "`deploy`: ship it", "the port is 8123"} {
		expectContains(t, lead.team.setup.System, wanted)
	}
	if encoded, err := json.Marshal(lead.team.setup.Tools); err != nil {
		t.Errorf("tool definitions are not JSON: %v, %s", err, encoded)
	}
}

func expectContains(t *testing.T, text, wanted string) {
	t.Helper()
	if !strings.Contains(text, wanted) {
		t.Errorf("%q is missing in:\n%s", wanted, text)
	}
}

func mustWrite(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o700)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
