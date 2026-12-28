package agent

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
	"github.com/jeonghyeon-net/whale/agent/tool/subagent"
)

type testUser struct{}

func (testUser) Ask(context.Context, []ask_user_question.Question) ([]ask_user_question.Answer, error) {
	return nil, nil
}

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
	expectSubagentSees(t, "subagent_fork", "it starts with: the secret is 42")
	expectSubagentSees(t, "subagent", "it starts with: <system-reminder>\nYou are a subagent")
}

func TestForkSessionCopiesHistoryWithoutChangingOriginal(t *testing.T) {
	options, seen := testOptions(t, {
		{"remember ORCA42", say("noted")},
		{"what is the secret", sayAbout(func(request loop.Request) string {
			return "inherited: " + firstText(request)
		})},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "remember ORCA42"})
	if err := lead.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	before := len(lead.Messages())
	path, err := lead.ForkSessionPath()
	if err != nil {
		t.Fatal(err)
	}
	if path == lead.SessionPath() {
		t.Fatal("the fork reused the original session path")
	}
	forked, err := Open(t.Context(), path, options)
	if err != nil {
		t.Fatal(err)
	}
	defer forked.Close()
	forked.Send({Text: "what is the secret"})
	if err := forked.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return seen.has("inherited: remember ORCA42") })
	if len(lead.Messages()) != before {
		t.Fatalf("the original session changed from %d to %d messages", before, len(lead.Messages()))
	}
}

func TestForkSessionHasItsOwnGoal(t *testing.T) {
	options, _ := testOptions(t, fakeModel{{"", say("ok")}})
	lead := mustStart(t, options)
	if err := lead.SetGoal("parent objective"); err != nil {
		t.Fatal(err)
	}
	path, err := lead.ForkSessionPath()
	if err != nil {
		t.Fatal(err)
	}
	forked, err := Open(t.Context(), path, options)
	if err != nil {
		t.Fatal(err)
	}
	defer forked.Close()
	if forked.IsPursuingGoal() {
		t.Fatal("the fork inherited the parent's active goal")
	}
	if err := forked.SetGoal("fork objective"); err != nil {
		t.Fatal(err)
	}
	if got := lead.DescribeGoal(); !strings.Contains(got, "parent objective") || strings.Contains(got, "fork objective") {
		t.Fatalf("parent goal changed: %q", got)
	}
	if got := forked.DescribeGoal(); !strings.Contains(got, "fork objective") {
		t.Fatalf("fork goal missing: %q", got)
	}
}

func TestForkSessionUsesCurrentToolSetup(t *testing.T) {
	options, seen := testOptions(t, fakeModel{
		{"parent", say("ok")},
		{"child", sayAbout(func(request loop.Request) string {
			for _, tool := range request.Context.Setup.Tools {
				if string(tool.Name) == "ask_user_question" {
					return "has ask_user_question"
				}
			}
			return "no ask_user_question"
		})},
	})
	options.User = testUser{}
	lead := mustStart(t, options)
	lead.Send({Text: "parent"})
	if err := lead.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	path, err := lead.ForkSessionPath()
	if err != nil {
		t.Fatal(err)
	}
	forkOptions := options
	forkOptions.User = nil
	forked, err := Open(t.Context(), path, forkOptions)
	if err != nil {
		t.Fatal(err)
	}
	defer forked.Close()
	forked.Send({Text: "child"})
	if err := forked.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return seen.has("no ask_user_question") })
}

func expectSubagentSees(t *testing.T, kind session.ToolName, wanted string) {
	t.Helper()
	options, seen := testOptions(t, {
		{"Background subagent", sayAbout(lastText)},
		{"the secret is 42", say("noted")},
		{"hand it over", use(kind, `{"description":"ask","prompt":"what did you hear"}`)},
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
	fresh := subagents{lead}
	for range 50 {
		mustSpawn(t, fresh)
	}
	child := subagents{lead.team.members[0].awake}
	if _, err := child.Start(t.Context(), {Description: "d", Prompt: "p"}); err == nil || !strings.Contains(err.Error(), "depth") {
		t.Errorf("a subagent of a subagent got %v", err)
	}
	if listed := (agents{lead}).List(); !strings.Contains(listed, "agent-50 [running] — d") {
		t.Errorf("got %s", listed)
	}
}

func mustSpawn(t *testing.T, from subagents) {
	t.Helper()
	if _, err := from.Start(t.Context(), {Description: "d", Prompt: "p"}); err != nil {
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
	second, err := Resume(t.Context(), path, options)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	second.Send({Text: "and now"})
	eventually(t, func() bool { return seen.has("6 messages, first: hello") })
}

func TestCloseWhileEverythingIsBusy(t *testing.T) {
	options, _ := testOptions(t, {
		{"first task", use("bash", `{"description":"d","command":"sleep 100","run_in_background":true}`)},
		{"", use("send_message", `{"agent":"lead","message":"more"}`)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "first task"})
	for range 8 {
		mustSpawn(t, subagents{lead})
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
		expectContains(t, lead.currentModel().setup.System, wanted)
	}
	if encoded, err := json.Marshal(lead.currentModel().setup.Tools); err != nil {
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

func TestSubagentsRunOnTheChosenModel(t *testing.T) {
	options, seen := testOptions(t, {
		{"Background subagent", sayAbout(lastText)},
		{"first task", use("subagent", `{"description":"d","prompt":"work","provider":"test","model":"small","reasoning_effort":"low"}`)},
		{"", say("waiting")},
	})
	options.Providers["test"].(fakeProvider)["small"] = fakeModel{{"", say("the small model answered")}}
	lead := mustStart(t, options)
	lead.Send({Text: "first task"})
	eventually(t, func() bool { return seen.has("the small model answered") })
	expectContains(t, lead.team.members[0].model.setup.System, "powered by the small model")
}

func TestSubagentModelRules(t *testing.T) {
	options, _ := testOptions(t, {{"", say("done")}})
	options.Providers["test"].(fakeProvider)["small"] = fakeModel{{"", say("small")}}
	options.SubagentModels = {Default: {Provider: "test", Model: "small"}, Allowed: {{Provider: "test", Model: "small"}}}
	lead := mustStart(t, options)
	chosen, err := lead.modelFor(t.Context(), {})
	if err != nil || chosen.route.Model != "small" {
		t.Errorf("got %v, %v", chosen, err)
	}
	for wanted, task := range map[string]subagent.Task{
		"not allowed":         {Provider: "test", Model: "fake"},
		"no reasoning effort": {Provider: "test", Model: "small", ReasoningEffort: "extreme"},
	} {
		_, err := lead.modelFor(t.Context(), task)
		expectContains(t, fmt.Sprint(err), wanted)
	}
	listed, _ := subagentModels{lead.team}.Describe(t.Context(), "test", "")
	if strings.Contains(listed, "fake") || !strings.Contains(listed, "small") {
		t.Errorf("got %s", listed)
	}
}

func TestModelChangesBetweenTurns(t *testing.T) {
	options, seen := testOptions(t, {{"", say("from fake")}})
	options.Providers["test"].(fakeProvider)["small"] = fakeModel{{"", sayAbout(func(request loop.Request) string {
		return "small knows: " + firstText(request)
	})}}
	lead := mustStart(t, options)
	lead.Send({Text: "remember 7"})
	lead.Wait(t.Context())
	if err := lead.ChangeModel(t.Context(), {Provider: "test", Model: "small", Effort: "high"}); err != nil {
		t.Fatal(err)
	}
	lead.Send({Text: "now"})
	eventually(t, func() bool { return seen.has("small knows: remember 7") })
}

func TestGoalKeepsWorkingUntilItIsComplete(t *testing.T) {
	options, seen := testOptions(t, {
		{"finish it", use("create_goal", `{"objective":"count to three"}`)},
		{"Round: 3", use("update_goal", `{"action":"complete"}`)},
		{"This autonomous run is ending", say("counted")},
		{"", say("still counting")},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "finish it"})
	eventually(t, func() bool { return seen.has("counted") && !lead.IsAnyoneBusy() })
	if goal := lead.team.goal.current; goal.RoundsStarted != 3 || goal.Phase != goalComplete {
		t.Errorf("got %+v", goal)
	}
}

func TestGoalStopsAtItsLimit(t *testing.T) {
	options, seen := testOptions(t, {
		{"finish it", use("create_goal", `{"objective":"never ends","max_goal_rounds":2}`)},
		{"all 2 rounds are used", say("out of rounds")},
		{"", say("still going")},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "finish it"})
	eventually(t, func() bool { return seen.has("out of rounds") && !lead.IsAnyoneBusy() })
}

func TestResumedGoalWaitsForTheUser(t *testing.T) {
	options, seen := testOptions(t, {
		{"finish it", use("create_goal", `{"objective":"long work"}`)},
		{"go on", use("update_goal", `{"action":"resume"}`)},
		{"Round: 2", use("update_goal", `{"action":"complete"}`)},
		{"Round: 1", use("bash", `{"command":"sleep 60","description":"wait"}`)},
		{"This autonomous run is ending", say("done at last")},
		{"", say("ok")},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "finish it"})
	eventually(t, func() bool { return lead.team.goal.roundsStarted() == 1 })
	lead.Close()
	again, err := Resume(t.Context(), lead.SessionPath(), options)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if again.IsAnyoneBusy() {
		t.Error("the goal went on by itself")
	}
	again.Send({Text: "go on"})
	eventually(t, func() bool { return seen.has("done at last") })
}

func (s *savedGoal) roundsStarted() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.current.RoundsStarted
}

func TestASubagentKeepsItsJobsWhileItSleeps(t *testing.T) {
	var options Options
	var seen *answers
	options, seen = testOptions(t, {
		{"start", use("subagent", `{"description":"d","name":"helper","prompt":"list the job"}`)},
		{"list the job", use("bash", `{"description":"d","command":"echo kept-output","run_in_background":true}`)},
		{"again", use("send_message", `{"agent":"helper","message":"show the jobs"}`)},
		{"show the jobs", use("job_list", `{}`)},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "start"})
	eventually(t, func() bool { return seen.has("helper finished") && countAwake(lead.team) == 0 })
	lead.Send({Text: "again"})
	eventually(t, func() bool { return seen.has("[bash] completed") })
}

func TestInterruptingASubagentStopsItsJobs(t *testing.T) {
	options, seen := testOptions(t, {
		{"start", use("subagent", `{"description":"d","name":"helper","prompt":"run the server"}`)},
		{"run the server", use("bash", `{"description":"d","command":"sleep 100","run_in_background":true}`)},
		{"stop it", use("interrupt_agent", `{"agent":"helper"}`)},
		{"", sayAbout(lastText)},
	})
	lead := mustStart(t, options)
	lead.Send({Text: "start"})
	eventually(t, func() bool { return seen.has("its background jobs still run") })
	expectContains(t, lead.DescribeAgents(), "helper [waiting for its background jobs]")
	lead.Send({Text: "stop it"})
	eventually(t, func() bool { return countAwake(lead.team) == 0 })
}

func TestAnUnsavedGoalKeepsTheOldFile(t *testing.T) {
	saved := savedGoal{path: filepath.Join(t.TempDir(), "goal.json")}
	saved.change(func(one *goal) error { return one.start("first", 0) })
	os.Mkdir(saved.path+".new", 0o700)
	if _, err := saved.change(func(one *goal) error { one.Objective = "second"; return nil }); err == nil {
		t.Fatal("the goal was saved")
	}
	content, _ := os.ReadFile(saved.path)
	expectContains(t, string(content), "first")
}
