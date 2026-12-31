package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

type runningTool struct {
	call    session.ToolCall
	started time.Time
	title   string
}

type toolReport struct {
	id      session.ToolCallID
	name    string
	title   string
	mark    style
	painted style
	summary []string
	image   []string
	change  change
	hidden  int
	left    int
}

func (f *feed) finishTool(finished loop.ToolFinished) {
	index := slices.IndexFunc(f.tools, func(one runningTool) bool { return one.call.ID == finished.CallID })
	if index < 0 {
		return
	}
	call, took := f.tools[index].call, time.Since(f.tools[index].started)
	f.tools = slices.Delete(f.tools, index, index+1)
	if call.Name == "set_session_title" && finished.Err == nil {
		f.hasNewTitle = true
	}
	if call.Name == "todo_write" && finished.Err == nil {
		f.todos, _ = todo_write.Parse([]byte(call.Arguments))
		return
	}
	f.addTool(call, string(finished.Result), took, finished.Err)
}

func (f *feed) addTool(call session.ToolCall, result string, took time.Duration, err error) {
	if call.Name == "ask_user_question" && err == nil {
		return
	}
	if f.results != nil {
		f.results[call.ID] = result
	}
	mark := accent
	if strings.HasPrefix(string(call.Name), "mcp__") {
		mark = aqua
	}
	report := toolReport{id: call.ID, name: toolTitle(call.Name), title: strings.Clone(f.describe(call)), mark: mark}
	switch {
	case errors.Is(err, context.Canceled):
		report.mark, report.summary = red, []string{markMascot(say.stoppedIt)}
	case err != nil:
		report.mark, report.painted = red, red
		report.preview(fmt.Sprintf(say.resultError, err.Error()))
	default:
		report.change = f.readChange(call)
		report.describeResult(call, result, took)
	}
	report.image, f.images = f.images, nil
	f.add(toolEntry, report.draw)
}

const previewLines = 3

func (r *toolReport) preview(text string) {
	lines := strings.Split(strings.Trim(clean(text), "\n"), "\n")
	r.hidden = max(0, len(lines)-previewLines)
	for _, line := range lines[:len(lines)-r.hidden] {
		r.summary = append(r.summary, strings.Clone(line))
	}
	if strings.TrimSpace(text) == "" {
		r.summary = []string{say.resultNoOutput}
	}
}

func (r toolReport) draw(shown frame) []string {
	full, isKept := shown.results[r.id]
	if shown.results == nil || !isKept {
		return slices.Concat(r.header(shown.columns, shown.results != nil), r.short(shown.columns))
	}
	lines := r.painted.paintAll(wrapLines(strings.Trim(clean(full), "\n"), shown.columns-replyWidth))
	return slices.Concat(r.header(shown.columns, true), replyLines(lines), r.image, r.change.lines(shown.columns))
}

func (r toolReport) header(columns int, isFull bool) []string {
	return toolHeader(r.mark, r.name, r.title, columns, isFull)
}

func (r toolReport) short(columns int) []string {
	var lines []string
	for _, line := range r.summary {
		lines = append(lines, r.painted.paint(cut(line, columns-replyWidth)))
	}
	switch {
	case r.left > 0:
		lines = append(lines, dim.paint(fmt.Sprintf(say.resultMore, say.lines.of(r.left))))
	case r.hidden > 0 && len(lines) == 1:
		lines[0] += dim.paint(say.resultExpandInline)
	case r.hidden > 0:
		lines = append(lines, dim.paint(fmt.Sprintf(say.resultExpand, say.lines.of(r.hidden))))
	}
	return append(append(replyLines(lines), r.image...), r.change.lines(columns)...)
}

func toolHeader(mark style, name, title string, columns int, isFull bool) []string {
	if !isFull {
		title = shorten(title, max(1, columns-textWidth(name)-3))
	}
	painted := mark.paint(name)
	if title != "" {
		painted += dim.paint("(" + title + ")")
	}
	return wrapWords(painted, columns)
}

func (f *feed) describe(call session.ToolCall) string {
	return strings.ReplaceAll(describeCall(call), f.directory+"/", "")
}
