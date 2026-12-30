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
	return visible(shown.takeNew(60, false))
}

func visible(lines []string) string {
	text := styleSequence.ReplaceAllString(strings.Join(lines, "\n"), "")
	var trimmed []string
	for line := range strings.SplitSeq(text, "\n") {
		trimmed = append(trimmed, strings.TrimRight(line, " "))
	}
	return strings.Join(trimmed, "\n")
}

func TestAnswerIsShownLineByLine(t *testing.T) {
	shown := newFeed("/work")
	want(t, showAll(shown, loop.Shown{Delta: {Reasoning: "hmm"}}), "")
	want(t, visible(shown.belowStatus(20)), "  hmm")
	want(t, showAll(shown, loop.Shown{Delta: {Text: "\n\n**one**\n\ntw"}}), "\n\none")
	want(t, visible(shown.view(20)), "tw")
	want(t, showAll(shown, loop.Shown{Delta: {Text: "o\x1b[2J"}}, loop.Replied{Reply: {Message: {ContextTokens: 7}}}), "\ntwo[2J")
	want(t, len(shown.view(20)), 0)
	want(t, shown.tokens.context, 7)
	want(t, showAll(shown, loop.Shown{Delta: {Text: "next\n"}}), "\nnext")
}

func TestTheConversationFollowsTheWidth(t *testing.T) {
	shown := newFeed("/work")
	showAll(shown, loop.Shown{Delta: {Text: "- 가나다 라마바 **사아 자차**\n"}})
	want(t, visible(shown.takeNew(60, true)), "- 가나다 라마바 사아 자차")
	want(t, visible(shown.takeNew(12, true)), "- 가나다\n  라마바\n  사아 자차")
}

func TestToolsShowWhatTheyDid(t *testing.T) {
	shown := newFeed("/work")
	edit := session.ToolCall{ID: "1", Name: "edit", Arguments: `{"file_path":"/work/a.go","old_string":"a\nx\nb","new_string":"a\ny\nz\nb"}`}
	bash := session.ToolCall{ID: "2", Name: "bash", Arguments: `{"command":"go test"}`}
	got := showAll(shown, loop.ToolStarted{Call: edit}, loop.ToolStarted{Call: bash}, loop.ToolFinished{CallID: "1"})
	want(t, got, "Update(a.go)\n  Added 2 lines, removed 1 line\n    a\n  - x\n  + y\n  + z\n    b")
	want(t, visible(shown.view(40)), "Bash(go test)\n  Nibbling through it… 0s")
	got = showAll(shown, loop.ToolFinished{CallID: "2", Result: "1\n2\n3\n4\n5"})
	want(t, got, "\nBash(go test)\n  1\n  2\n  3\n  … +2 lines (ctrl+o to expand)")
	shown.results = map[session.ToolCallID]string{"2": "1\n2\n3\n4\n5"}
	want(t, strings.Contains(visible(shown.takeNew(60, true)), "  4\n  5"), true)
	shown.results = nil
	got = showAll(shown, loop.ToolStarted{Call: bash}, loop.ToolFinished{CallID: "2", Err: errors.New("boom")})
	want(t, strings.HasSuffix(got, "Bash(go test)\n  Error: boom"), true)
}

func TestTodosStayUntilAllAreDone(t *testing.T) {
	shown := newFeed("/work")
	todos := func(second string) session.ToolCall {
		return {ID: "1", Name: "todo_write", Arguments: session.EncodedJSON(`{"todos":[{"content":"a","status":"completed"},{"content":"b","status":"` + second + `"}]}`)}
	}
	showAll(shown, loop.ToolStarted{Call: todos("in_progress")}, loop.ToolFinished{CallID: "1"})
	want(t, visible(shown.todoLines(40)), "✔ a\n◼ b")
	showAll(shown, loop.ToolStarted{Call: todos("completed")}, loop.ToolFinished{CallID: "1"})
	want(t, len(shown.todoLines(40)), 0)
}

func TestSentMessagesWaitUntilTheyAreRead(t *testing.T) {
	shown := newFeed("/work")
	shown.waiting = []string{"hello"}
	want(t, visible(shown.waitingLines(40)), "❯ hello")
	want(t, showAll(shown, loop.InputRead{Message: {Content: {{Text: "<skill_content>"}, {Text: "hello"}}}}), "❯ hello")
	want(t, len(shown.waitingLines(40)), 0)
	want(t, showAll(shown, loop.InputRead{Message: {Content: {{Text: "<goal_round>\nObjective: x\n</goal_round>"}}}}), "\nObjective: x")
}

func TestTurnEndings(t *testing.T) {
	shown := newFeed("/work")
	want(t, showAll(shown, loop.TurnStarted{}, loop.Shown{Delta: {Text: "half"}}, loop.TurnFinished{Err: context.Canceled}), "half\n  Interrupted · What should Whale-chan do instead?")
	want(t, shown.turn.started.IsZero(), true)
	want(t, showAll(shown, loop.TurnFinished{Err: errors.New("no money")}), "  no money")
}

func TestEarlierMessagesAreShownAgain(t *testing.T) {
	shown := newFeed("/work")
	shown.replay([]session.Message{
		session.UserMessage{Content: {{Text: "fix it"}}},
		session.UserMessage{Content: {{Text: "<system-reminder>\nThe time is now 1.\n</system-reminder>"}}},
		session.UserMessage{Content: {{Text: "some notice"}}, IsNotice: true},
		session.AssistantMessage{Text: "sure", ToolCalls: {{ID: "1", Name: "read", Arguments: `{"file_path":"a"}`}}},
		session.ToolResult{CallID: "1", Content: {{Text: "1: x\n2: y"}}},
	})
	want(t, visible(shown.takeNew(60, false)), "❯ fix it\n\nsome notice\n\nsure\n\nRead(a)\n  Read 2 lines (ctrl+o to expand)")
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

func TestMarkdown(t *testing.T) {
	shown := newFeed("/work")
	got := showAll(shown, loop.Shown{Delta: {Text: "## Title\n1. run `a**b**` and **c**\n```go\n# not a title\n```\n2 * 3 * 4\n|a|b|\n|-|-|\n|가|`x`|\n\nend\n"}})
	want(t, got, `Title
1. run a**b** and c
  # not a title
2 * 3 * 4
┌────┬───┐
│ a  │ b │
├────┼───┤
│ 가 │ x │
└────┴───┘

end`)
}

func TestAnswersLoseNoLetters(t *testing.T) {
	for written, wanted := range map[string]string{
		"# 2**3 계산":                          "2**3 계산",
		"## `**kwargs` 설명":                   "**kwargs 설명",
		"## **굵은** 제목":                       "굵은 제목",
		"> 인용 **굵게**":                        "▎ 인용 굵게",
		"**kwargs 와 **opts":                  "**kwargs 와 **opts",
		"2**3 and 4**5, x*width*2":           "2**3 and 4**5, x*width*2",
		"f(x)*g(y)*2":                        "f(x)*g(y)*2",
		"*.go,*.ts, cmd/*test, lib/*spec":    "*.go,*.ts, cmd/*test, lib/*spec",
		"API**를** *기울임*으로 **`run`** 한다":      "API를 기울임으로 run 한다",
		"``a`b`` 와 `` `c` ``":                "a`b 와 `c`",
		`\*별\*`:                              "*별*",
		"|x| = 3 이면\n| grep foo":             "|x| = 3 이면\n| grep foo",
		"````md\n```go\nx\n```\n````\n**끝**": "  ```go\n  x\n  ```\n끝",
		"~~~\n**x**\n~~~\n끝":                 "  **x**\n끝",
	} {
		want(t, showAll(newFeed("/work"), loop.Shown{Delta: {Text: written + "\n\n"}}), wanted)
	}
	want(t, strings.Join(readCells(`|| a \| b | c |`), ";"), ";a | b;c")
}

func TestAUserSentenceIsNotTakenForANotice(t *testing.T) {
	want(t, noticeStart.MatchString("The goal is to fix the login"), false)
	want(t, noticeStart.MatchString("The goal stopped: no progress."), true)
}

func TestUserMessageHasSubtleBackground(t *testing.T) {
	previous, previousMessage := colorEnabled, message
	colorEnabled = true
	t.Setenv("COLORTERM", "truecolor")
	message = messageTint()
	defer func() { colorEnabled, message = previous, previousMessage }()
	lines := userLines("hello", 20)
	if len(lines) != 1 || !strings.Contains(lines[0], "48;2;37;43;56") || textWidth(lines[0]) != 20 {
		t.Fatalf("unexpected user lines: %q", lines)
	}
}

func TestToolHeadersAndMetadataUseSemanticColors(t *testing.T) {
	previous := colorEnabled
	colorEnabled = true
	defer func() { colorEnabled = previous }()
	header := strings.Join(toolHeader(accent, "Fetch", "https://example.com", 80, false), "\n")
	if !strings.Contains(header, string(accent)) || !strings.Contains(header, string(dim)+"(https://example.com)") {
		t.Fatalf("header = %q", header)
	}
	var report toolReport
	report.describeResult(session.ToolCall{Name: "web_fetch"}, strings.Repeat("x", 1000), 0)
	if report.painted != dim {
		t.Fatalf("summary style = %q", report.painted)
	}
	report = toolReport{}
	report.describeOutput("plain output")
	if report.painted != plain {
		t.Fatalf("output style = %q", report.painted)
	}
}

func TestWriteSummaryIsMutedButPreviewStaysReadable(t *testing.T) {
	previous := colorEnabled
	colorEnabled = true
	defer func() { colorEnabled = previous }()
	report := toolReport{title: "a.go", mark: accent}
	report.describeWritten(session.ToolCall{Arguments: `{"file_path":"a.go","content":"package main\n"}`})
	lines := report.short(80)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(lines[1], string(dim)) {
		t.Fatalf("write summary was not muted: %q", lines)
	}
	if report.painted != plain {
		t.Fatalf("preview style = %q", report.painted)
	}
	if !strings.Contains(joined, "package main") {
		t.Fatalf("preview missing: %q", joined)
	}
}
