package agent

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/ask_user_question"
)

type testUser struct{}

func (testUser) Ask(context.Context, []ask_user_question.Question) ([]ask_user_question.Answer, error) {
	return nil, nil
}

func TestForkedSessionKnowsTheConversationAndLeavesItAlone(t *testing.T) {
	options, seen := testOptions(t, {
		{"what is it", sayAbout(func(request loop.Request) string { return "inherited: " + firstText(request) })},
		{"", say("noted")},
	})
	lead := mustStart(t, options)
	send(t, lead, "remember ORCA42")
	before := len(lead.Messages())
	forked := mustFork(t, lead, options)
	send(t, forked, "what is it")
	if !seen.has("inherited: remember ORCA42") || len(lead.Messages()) != before || forked.SessionPath() == lead.SessionPath() {
		t.Fatalf("got %v with %d messages, want %d", seen.lead, len(lead.Messages()), before)
	}
}

func TestForkedSessionHasItsOwnGoal(t *testing.T) {
	options, _ := testOptions(t, {{"", say("ok")}})
	lead := mustStart(t, options)
	if err := lead.SetGoal("first objective"); err != nil {
		t.Fatal(err)
	}
	forked := mustFork(t, lead, options)
	if forked.IsPursuingGoal() {
		t.Fatal("the fork pursues the goal of the original")
	}
	if err := forked.SetGoal("second objective"); err != nil {
		t.Fatal(err)
	}
	if ours, theirs := lead.Goal().Objective, forked.Goal().Objective; !strings.Contains(ours, "first") || !strings.Contains(theirs, "second") {
		t.Fatalf("got %q and %q", ours, theirs)
	}
}

func TestForkedSessionUsesTheToolsItHas(t *testing.T) {
	canAsk := func(request loop.Request) string {
		isQuestion := func(tool session.ToolDefinition) bool { return tool.Name == "ask_user_question" }
		return fmt.Sprintf("can ask: %t", slices.ContainsFunc(request.Context.Setup.Tools, isQuestion))
	}
	options, seen := testOptions(t, {{"", sayAbout(canAsk)}})
	options.User = testUser{}
	lead := mustStart(t, options)
	send(t, lead, "original")
	options.User = nil
	send(t, mustFork(t, lead, options), "fork")
	if !seen.has("can ask: true\ncan ask: false") {
		t.Fatalf("got %v", seen.lead)
	}
}
