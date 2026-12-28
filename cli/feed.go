package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

type feed struct {
	directory   string
	finished    []byte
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
		f.finished = append(f.finished, '\n')
	}
	f.last = kind
	f.finished = append(append(f.finished, strings.TrimSuffix(text, "\n")...), '\n')
}

func (f *feed) takeFinished() string {
	taken := string(f.finished)
	f.finished = nil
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

func textIn(message session.UserMessage) string {
	var parts []string
	for _, content := range message.Content {
		parts = append(parts, content.Text)
	}
	return strings.Join(parts, "\n")
}
