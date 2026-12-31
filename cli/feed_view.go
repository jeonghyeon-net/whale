package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

func (f *feed) view(columns int) []string {
	f.columns = columns
	lines := f.unfinishedAnswer(columns)
	for _, tool := range f.tools {
		if tool.isQuestion() {
			continue
		}
		lines = append(lines, blankAfter(lines)...)
		title := tool.title
		if title == "" {
			title = f.describe(tool.call)
		}
		lines = append(lines, toolHeader(blinking(), toolTitle(tool.call.Name), title, columns, false)...)
		progress := runningToolText(time.Since(tool.started)) + elapsed(tool.started)
		lines = append(lines, replyLines([]string{dim.paint(cut(progress, columns-replyWidth))})...)
	}
	if len(f.subagents) > 0 {
		for _, name := range slices.Sorted(maps.Keys(f.subagents)) {
			line := blinking().paint("●") + " " + bold.paint(string(name)) + " " + dim.paint(shorten(f.subagents[name], columns))
			lines = append(lines, cut(line, columns))
		}
	}
	return lines
}

func (t runningTool) isQuestion() bool { return t.call.Name == "ask_user_question" }

func blankAfter(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	return {""}
}

func blinking() style {
	if time.Now().UnixMilli()/600%2 == 0 {
		return plain
	}
	return dim
}

func (f *feed) belowStatus(columns int) []string {
	var lines []string
	if f.reasoning != "" {
		written := wrapWords(strings.Join(strings.Fields(f.reasoning), " "), columns-replyWidth)
		lines = append(lines, thought.paintAll(written[max(0, len(written)-shownThoughtLines):])...)
	}
	lines = append(lines, f.todoLines(columns-replyWidth)...)
	return replyLines(lines)
}

func (f *feed) waitingLines(columns int) []string {
	var lines []string
	for _, text := range f.waiting {
		lines = append(lines, dim.paint("❯ "+shorten(text, columns-2)))
	}
	return lines
}

func (f *feed) todoLines(columns int) []string {
	isOpen := func(todo todo_write.Todo) bool { return todo.Status != todo_write.Completed }
	if f.hidesTodos || !slices.ContainsFunc(f.todos, isOpen) {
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
		return green.paint("✔ ") + dim.paint(struck.paint(text))
	case todo_write.InProgress:
		return accent.paint("◼ ") + bold.paint(text)
	}
	return "◻ " + text
}

func columnsOfText() int {
	columns, _ := windowSize()
	return columns - 1
}

func elapsed(since time.Time) string { return humanDuration(time.Since(since)) }

func inThousands(tokens int) string {
	if tokens < 1000 {
		return fmt.Sprint(tokens)
	}
	return fmt.Sprintf("%.1fk", float64(tokens)/1000)
}
