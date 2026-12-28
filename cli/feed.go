package main

import (
	"context"
	"errors"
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
	entries     []entry
	shown       int
	results     map[session.ToolCallID]string
	isAnswering bool
	isReplaying bool
	markdown    markdown
	answer      string
	reasoning   string
	tools       []runningTool
	subagents   map[agent.Name]string
	todos       []todo_write.Todo
	hidesTodos  bool
	waiting     []string
	problem     string
	titleDirty  bool
	turn        turn
	tokens      tokens
}

type turn struct {
	started      time.Time
	outputTokens int
}

type tokens struct {
	context int
	input   int
	cached  int
}

func newFeed(directory string) *feed {
	return &feed{directory: directory, subagents: map[agent.Name]string{}}
}

func (f *feed) note(text string) { f.addReply(clean(text), dim) }

func (f *feed) fail(err error) { f.addReply(clean(err.Error()), red) }

func (f *feed) addReply(text string, painted style) {
	f.add(replyEntry, func(shown frame) []string {
		return replyLines(wrapWords(painted.paint(text), shown.columns-replyWidth))
	})
}

func (f *feed) addRaw(text string) {
	f.add(replyEntry, func(frame) []string { return strings.Split(text, "\n") })
}

func (f *feed) addSignIn(address string) {
	f.add(replyEntry, func(shown frame) []string {
		return replyLines(wrapWords(tr("sign_in_page")+"\n"+address, max(1, shown.columns-replyWidth)))
	})
}

const replyWidth = 2

func replyLines(lines []string) []string { return hang(lines, "  ", "  ") }

func (f *feed) show(from agent.Name, event loop.Event) {
	if from != agent.LeadName {
		f.showSubagent(from, event)
		return
	}
	switch event := event.(type) {
	case loop.TurnStarted:
		f.turn = {started: time.Now()}
	case loop.InputRead:
		f.showInput(textIn(event.Message))
	case loop.Shown:
		f.showDelta(event.Delta)
	case loop.Replied:
		f.finishAnswer()
		f.count(event.Reply)
	case loop.Retrying:
		f.problem = trf("feed_retry_fmt", humanDuration(event.After), event.Cause)
	case loop.ToolStarted:
		f.tools = append(f.tools, {call: event.Call, started: time.Now()})
	case loop.ToolFinished:
		f.finishTool(event)
	case loop.TurnFinished:
		f.finishTurn(event.Err)
	}
}

func (f *feed) count(reply loop.Reply) {
	f.tokens.context = max(reply.Message.ContextTokens, reply.Usage.InputTokens+reply.Usage.OutputTokens)
	f.tokens.input += reply.Usage.InputTokens
	f.tokens.cached += reply.Usage.CachedTokens
	f.turn.outputTokens += reply.Usage.OutputTokens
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
	text = clean(text)
	f.add(userEntry, func(shown frame) []string { return userLines(text, shown.columns) })
}

func userLines(text string, columns int) []string {
	wrapped := wrapWords(text, columns-2)
	if !colorEnabled {
		return hang(wrapped, "❯ ", "  ")
	}
	lines := make([]string, len(wrapped))
	for index, line := range wrapped {
		prefix := "  "
		if index == 0 {
			prefix = string(accent) + "❯ " + "\x1b[39m"
		}
		width := textWidth(prefix + line)
		lines[index] = string(message) + prefix + line + strings.Repeat(" ", max(0, columns-width)) + resetStyle
	}
	return lines
}

const noticeableTurn = 10 * time.Second

func (f *feed) finishTurn(err error) {
	f.finishAnswer()
	worked := time.Since(f.turn.started)
	f.tools, f.problem, f.turn = nil, "", turn{}
	switch {
	case errors.Is(err, context.Canceled):
		if len(f.waiting) == 0 {
			f.addReply(tr("feed_interrupted"), dim)
		}
	case err != nil:
		f.fail(err)
	case worked >= noticeableTurn:
		line := dim.paint(finishLine(worked))
		f.add(noteEntry, func(frame) []string { return []string{line} })
	}
}

func (f *feed) showSubagent(from agent.Name, event loop.Event) {
	switch event := event.(type) {
	case loop.TurnStarted:
		f.subagents[from] = pickOne(trLines("subagent_thoughts"))
	case loop.ToolStarted:
		f.subagents[from] = toolTitle(event.Call.Name) + "(" + f.describe(event.Call) + ")"
	case loop.Retrying:
		f.subagents[from] = trf("subagent_retrying_fmt", event.Cause)
	case loop.TurnFinished:
		delete(f.subagents, from)
	}
}

func textIn(message session.UserMessage) string {
	var parts []string
	for _, content := range message.Content {
		parts = append(parts, content.Text)
	}
	return strings.Join(slices.DeleteFunc(parts, isHidden), "\n")
}

func isHidden(text string) bool {
	return text == "" || strings.HasPrefix(text, "<skill_content") || strings.HasPrefix(text, "<bash-input>")
}
