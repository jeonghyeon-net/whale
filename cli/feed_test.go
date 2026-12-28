package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func showAll(shown *feed, events ...loop.Event) string {
	for _, event := range events {
		shown.show(agent.LeadName, event)
	}
	return styleSequence.ReplaceAllString(shown.takeFinished(), "")
}

func TestAnswerIsPrintedLineByLine(t *testing.T) {
	shown := newFeed("/work")
	want(t, showAll(shown, loop.Shown{Delta: {Reasoning: "hmm"}}), "")
	wantLines(t, shown.view(20), dim.paint("hmm"))
	want(t, showAll(shown, loop.Shown{Delta: {Text: "\n\n**one**\ntw"}}), "one\n")
	wantLines(t, shown.view(20), "tw")
	want(t, showAll(shown, loop.Shown{Delta: {Text: "o\x1b[2J"}}, loop.Replied{Reply: {Message: {ContextTokens: 7}}}), "two[2J\n")
	want(t, len(shown.view(20)), 0)
	want(t, shown.usedTokens, 7)
}

func TestToolsShowWhatTheyDid(t *testing.T) {
	shown := newFeed("/work")
	edit := session.ToolCall{ID: "1", Name: "edit", Arguments: `{"file_path":"/work/a.go","old_string":"x","new_string":"y\nz"}`}
	bash := session.ToolCall{ID: "2", Name: "bash", Arguments: `{"command":"go test"}`}
	got := showAll(shown, loop.ToolStarted{Call: edit}, loop.ToolStarted{Call: bash}, loop.ToolFinished{CallID: "1"})
	want(t, got, "● edit a.go 0s\n  -x\n  +y\n  +z\n")
	want(t, len(shown.view(40)), 1)
	got = showAll(shown, loop.ToolFinished{CallID: "2", Result: "1\n2\n3\n4\n5\n6\n7"})
	want(t, got, "● bash go test 0s\n  … 2 more lines\n  3\n  4\n  5\n  6\n  7\n")
	got = showAll(shown, loop.ToolStarted{Call: bash}, loop.ToolFinished{CallID: "2", Err: errors.New("boom")})
	want(t, got, "● bash go test 0s\n  boom\n")
}

func TestTodosStayUntilAllAreDone(t *testing.T) {
	shown := newFeed("/work")
	todos := func(second string) session.ToolCall {
		return {ID: "1", Name: "todo_write", Arguments: session.EncodedJSON(`{"todos":[{"content":"a","status":"completed"},{"content":"b","status":"` + second + `"}]}`)}
	}
	showAll(shown, loop.ToolStarted{Call: todos("in_progress")}, loop.ToolFinished{CallID: "1"})
	wantLines(t, shown.view(40), dim.paint("✓ a"), yellow.paint("▸ b"))
	showAll(shown, loop.ToolStarted{Call: todos("completed")}, loop.ToolFinished{CallID: "1"})
	want(t, len(shown.view(40)), 0)
}

func TestSentMessagesWaitUntilTheyAreRead(t *testing.T) {
	shown := newFeed("/work")
	shown.waiting = []string{"hello"}
	want(t, len(shown.view(40)), 1)
	want(t, showAll(shown, loop.InputRead{Message: {Content: {{Text: "hello"}}}}), "› hello\n")
	want(t, len(shown.view(40)), 0)
	want(t, showAll(shown, loop.InputRead{Message: {Content: {{Text: "<goal_round>\nObjective: x\n</goal_round>"}}}}), "\n· Objective: x\n")
}

func TestTurnEndings(t *testing.T) {
	shown := newFeed("/work")
	want(t, showAll(shown, loop.TurnStarted{}, loop.Shown{Delta: {Text: "half"}}, loop.TurnFinished{Err: context.Canceled}), "half\n\ninterrupted\n")
	want(t, shown.turnStarted.IsZero(), true)
	want(t, showAll(shown, loop.TurnFinished{Err: errors.New("no money")}), "no money\n")
}

func TestEarlierMessagesAreShownAgain(t *testing.T) {
	shown := newFeed("/work")
	shown.replay([]session.Message{
		session.UserMessage{Content: {{Text: "fix it"}}},
		session.UserMessage{Content: {{Text: "<system-reminder>\nThe time is now 1.\n</system-reminder>"}}},
		session.AssistantMessage{Text: "sure", ToolCalls: {{ID: "1", Name: "read", Arguments: `{"file_path":"a"}`}}},
		session.ToolResult{CallID: "1"},
	})
	got := styleSequence.ReplaceAllString(shown.takeFinished(), "")
	if !strings.HasPrefix(got, "› fix it\n") || !strings.HasSuffix(got, "\nsure\n\n● read a\n") {
		t.Errorf("got %q", got)
	}
}

func TestOnlyTheEndOfALongThoughtIsKept(t *testing.T) {
	shown := newFeed("/work")
	for range 100_000 {
		shown.think("생각 ")
	}
	if len(shown.reasoning) > 4*shownThoughtLines*columnsOfText()*utf8.UTFMax || !strings.HasSuffix(shown.reasoning, "생각 ") {
		t.Fatal(len(shown.reasoning))
	}
}
