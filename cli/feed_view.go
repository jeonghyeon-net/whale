package main

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/tool/todo_write"
)

func (f *feed) view(columns int) []string {
	var lines []string
	if f.answer != "" {
		lines = append(lines, strings.Split(wrapWords(f.answer, columns), "\n")...)
	}
	if f.reasoning != "" {
		thought := wrap(strings.Join(strings.Fields(f.reasoning), " "), columns)
		lines = append(lines, dim.paintAll(thought[max(0, len(thought)-shownThoughtLines):])...)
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

func columnsOfText() int {
	columns, _ := windowSize()
	return columns - 1
}

func indent(text string) string { return "  " + strings.ReplaceAll(text, "\n", "\n  ") }

func elapsed(since time.Time) string { return time.Since(since).Round(time.Second).String() }
