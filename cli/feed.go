package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

type runningTool struct {
	call    session.ToolCall
	started time.Time
}

type feed struct {
	directory   string
	finished    string
	last        blockKind
	markdown    markdown
	answer      string
	reasoning   string
	tools       []runningTool
	subagents   map[agent.Name]string
	todos       []todo_write.Todo
	waiting     []string
	problem     string
	turnStarted time.Time
	usedTokens  int
}

type blockKind string

const (
	answerBlock blockKind = "answer"
	toolBlock   blockKind = "tool"
	userBlock   blockKind = "user"
	noteBlock   blockKind = "note"
)

func newFeed(directory string) *feed {
	return &feed{directory: directory, subagents: map[agent.Name]string{}}
}

func (f *feed) print(kind blockKind, text string) {
	if f.last != "" && (f.last != kind || kind == userBlock) {
		f.finished += "\n"
	}
	f.last = kind
	f.finished += strings.TrimSuffix(text, "\n") + "\n"
}

func (f *feed) takeFinished() string {
	taken := f.finished
	f.finished = ""
	return taken
}

func (f *feed) note(text string) { f.print(noteBlock, dim.paint(clean(text))) }

func (f *feed) fail(err error) { f.print(noteBlock, red.paint(clean(err.Error()))) }

func (f *feed) show(from agent.Name, event loop.Event) {
	if from != agent.LeadName {
		f.showSubagent(from, event)
		return
	}
	switch event := event.(type) {
	case loop.TurnStarted:
		f.turnStarted = time.Now()
	case loop.InputRead:
		f.showInput(textIn(event.Message))
	case loop.Shown:
		f.showDelta(event.Delta)
	case loop.Replied:
		f.finishAnswer()
		f.usedTokens = max(event.Message.ContextTokens, event.Usage.InputTokens+event.Usage.OutputTokens)
	case loop.Retrying:
		f.problem = fmt.Sprintf("retrying in %s: %v", event.After.Round(time.Second), event.Cause)
	case loop.ToolStarted:
		f.tools = append(f.tools, {call: event.Call, started: time.Now()})
	case loop.ToolFinished:
		f.finishTool(event)
	case loop.TurnFinished:
		f.finishTurn(event.Err)
	}
}

func (f *feed) showInput(text string) {
	if index := slices.Index(f.waiting, text); index >= 0 {
		f.waiting = slices.Delete(f.waiting, index, index+1)
		f.showUser(text)
		return
	}
	f.showNotice(text)
}

func (f *feed) showUser(text string) {
	f.print(userBlock, bold.paint("› "+strings.ReplaceAll(clean(text), "\n", "\n  ")))
}

func (f *feed) showNotice(text string) {
	lines := strings.Split(text, "\n")
	index := slices.IndexFunc(lines, func(line string) bool { return line != "" && !strings.HasPrefix(line, "<") })
	if index >= 0 {
		f.note("· " + shorten(lines[index], columnsOfText()-2))
	}
}

func (f *feed) showDelta(delta loop.Delta) {
	f.problem = ""
	if delta.Restarted {
		f.finishAnswer()
		f.note("the answer starts again")
	}
	if delta.Reasoning != "" {
		f.reasoning += clean(delta.Reasoning)
	}
	if delta.Text == "" {
		return
	}
	f.reasoning = ""
	f.answer += clean(delta.Text)
	if end := strings.LastIndexByte(f.answer, '\n'); end >= 0 {
		f.printAnswer(f.answer[:end])
		f.answer = f.answer[end+1:]
	}
}

func (f *feed) printAnswer(text string) {
	for line := range strings.SplitSeq(text, "\n") {
		f.printAnswerLine(line)
	}
}

func (f *feed) printAnswerLine(line string) {
	if line != "" || f.last == answerBlock {
		f.print(answerBlock, f.markdown.render(line, columnsOfText()))
	}
}

func (f *feed) finishAnswer() {
	if f.answer != "" {
		f.printAnswer(f.answer)
	}
	f.answer, f.reasoning, f.markdown = "", "", markdown{}
}

func (f *feed) finishTool(finished loop.ToolFinished) {
	index := slices.IndexFunc(f.tools, func(one runningTool) bool { return one.call.ID == finished.CallID })
	if index < 0 {
		return
	}
	tool := f.tools[index]
	f.tools = slices.Delete(f.tools, index, index+1)
	if tool.call.Name == "todo_write" && finished.Err == nil {
		f.todos, _ = todo_write.Parse([]byte(tool.call.Arguments))
		return
	}
	if tool.call.Name == "ask_user_question" && finished.Err == nil {
		return
	}
	f.printTool(tool.call, " "+elapsed(tool.started), finished.Err)
	if errors.Is(finished.Err, context.Canceled) {
		return
	}
	if finished.Err != nil {
		f.print(toolBlock, red.paint(indent(clean(finished.Err.Error()))))
		return
	}
	if preview := previewResult(tool.call, string(finished.Result)); preview != "" {
		f.print(toolBlock, dim.paint(indent(preview)))
	}
}

func (f *feed) printTool(call session.ToolCall, suffix string, err error) {
	mark := green
	if err != nil {
		mark = red
	}
	title := shorten(f.describe(call), columnsOfText()-len(call.Name)-len(suffix)-4)
	f.print(toolBlock, mark.paint("●")+" "+bold.paint(string(call.Name))+" "+title+dim.paint(suffix)+"\n"+changedLines(call))
}

func (f *feed) describe(call session.ToolCall) string {
	return strings.ReplaceAll(describeCall(call), f.directory+"/", "")
}

func (f *feed) finishTurn(err error) {
	f.finishAnswer()
	f.tools, f.problem, f.turnStarted = nil, "", time.Time{}
	if errors.Is(err, context.Canceled) {
		f.note("interrupted")
	} else if err != nil {
		f.fail(err)
	}
}

func (f *feed) showSubagent(from agent.Name, event loop.Event) {
	switch event := event.(type) {
	case loop.TurnStarted:
		f.subagents[from] = "thinking"
	case loop.ToolStarted:
		f.subagents[from] = string(event.Call.Name) + " " + f.describe(event.Call)
	case loop.Retrying:
		f.subagents[from] = fmt.Sprintf("retrying: %v", event.Cause)
	case loop.TurnFinished:
		delete(f.subagents, from)
	}
}

func (f *feed) replay(messages []session.Message) {
	for _, message := range messages {
		f.replayMessage(message)
	}
}

func (f *feed) replayMessage(message session.Message) {
	switch message := message.(type) {
	case session.UserMessage:
		f.replayInput(textIn(message))
	case session.AssistantMessage:
		f.replayAnswer(message)
	}
}

func (f *feed) replayInput(text string) {
	if strings.HasPrefix(text, "<") {
		f.showNotice(text)
		return
	}
	f.showUser(text)
}

func (f *feed) replayAnswer(message session.AssistantMessage) {
	f.showDelta({Text: message.Text})
	f.finishAnswer()
	f.usedTokens = message.ContextTokens
	for _, call := range message.ToolCalls {
		f.printTool(call, "", nil)
	}
}

func (f *feed) view(columns int) []string {
	var lines []string
	if f.answer != "" {
		lines = append(lines, strings.Split(wrapWords(f.answer, columns), "\n")...)
	}
	if f.reasoning != "" {
		thought := wrap(strings.Join(strings.Fields(f.reasoning), " "), columns)
		lines = append(lines, dim.paintAll(thought[max(0, len(thought)-3):])...)
	}
	for _, tool := range f.tools {
		title := shorten(string(tool.call.Name)+" "+f.describe(tool.call), columns-12)
		lines = append(lines, yellow.paint("○ ")+title+dim.paint(" "+elapsed(tool.started)))
	}
	for _, name := range slices.Sorted(maps.Keys(f.subagents)) {
		lines = append(lines, cyan.paint("◆ "+string(name))+" "+dim.paint(shorten(f.subagents[name], columns-textWidth(string(name))-4)))
	}
	lines = append(lines, f.todoLines(columns)...)
	for _, text := range f.waiting {
		lines = append(lines, dim.paint("› "+shorten(text, columns-2)))
	}
	return lines
}

func (f *feed) todoLines(columns int) []string {
	isOpen := func(todo todo_write.Todo) bool { return todo.Status != todo_write.Completed }
	if !slices.ContainsFunc(f.todos, isOpen) {
		return nil
	}
	var lines []string
	for _, todo := range f.todos {
		lines = append(lines, todoLine(todo, shorten(clean(todo.Content), columns-2)))
	}
	return lines
}

func todoLine(todo todo_write.Todo, text string) string {
	switch todo.Status {
	case todo_write.Completed:
		return dim.paint("✓ " + text)
	case todo_write.InProgress:
		return yellow.paint("▸ " + text)
	}
	return "  " + text
}

func textIn(message session.UserMessage) string {
	var parts []string
	for _, content := range message.Content {
		parts = append(parts, content.Text)
	}
	return strings.Join(parts, "\n")
}

func columnsOfText() int {
	columns, _ := windowSize()
	return columns - 1
}

func indent(text string) string { return "  " + strings.ReplaceAll(text, "\n", "\n  ") }

func elapsed(since time.Time) string { return time.Since(since).Round(time.Second).String() }
