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
}

type toolReport struct {
	id      session.ToolCallID
	name    string
	title   string
	mark    style
	painted style
	summary []string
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
	report := toolReport{id: call.ID, name: toolTitle(call.Name), title: strings.Clone(f.describe(call)), mark: green}
	switch {
	case errors.Is(err, context.Canceled):
		report.mark, report.summary = red, []string{"Interrupted"}
	case err != nil:
		report.mark, report.painted = red, red
		report.preview("Error: " + err.Error())
	default:
		report.change = f.readChange(call)
		report.describeResult(call, result, took)
	}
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
		r.summary = []string{"(No output)"}
	}
}

func (r toolReport) draw(shown frame) []string {
	full, isKept := shown.results[r.id]
	if shown.results == nil || !isKept {
		return slices.Concat(r.header(shown.columns, shown.results != nil), r.short(shown.columns))
	}
	lines := r.painted.paintAll(wrapLines(strings.Trim(clean(full), "\n"), shown.columns-replyWidth))
	return slices.Concat(r.header(shown.columns, true), replyLines(lines), r.change.lines(shown.columns))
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
		lines = append(lines, dim.paint("… +"+countOf(r.left, "line")))
	case r.hidden > 0 && len(lines) == 1:
		lines[0] += dim.paint(" (ctrl+o to expand)")
	case r.hidden > 0:
		lines = append(lines, dim.paint(fmt.Sprintf("… +%s (ctrl+o to expand)", countOf(r.hidden, "line"))))
	}
	return append(replyLines(lines), r.change.lines(columns)...)
}

func toolHeader(mark style, name, title string, columns int, isFull bool) []string {
	if !isFull {
		title = shorten(title, 2*columns-textWidth(name)-8)
	}
	if title != "" {
		title = "(" + title + ")"
	}
	return hang(wrapWords(bold.paint(name)+title, columns-2), mark.paint("●")+" ", "  ")
}

func (f *feed) describe(call session.ToolCall) string {
	return strings.ReplaceAll(describeCall(call), f.directory+"/", "")
}
