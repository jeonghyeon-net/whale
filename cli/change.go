package main

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type change []string

func readChange(call session.ToolCall) change {
	var arguments struct {
		Old     string `json:"old_string"`
		New     string `json:"new_string"`
		Input   string `json:"input"`
		Content string `json:"content"`
	}
	json.Unmarshal([]byte(call.Arguments), &arguments)
	switch call.Name {
	case "edit":
		return editedLines(arguments.Old, arguments.New)
	case "apply_patch":
		return patchedLines(arguments.Input)
	case "write":
		return marked("+", arguments.Content)
	}
	return nil
}

func editedLines(before, after string) change {
	old, new := splitLines(before), splitLines(after)
	first := 0
	for first < min(len(old), len(new)) && old[first] == new[first] {
		first++
	}
	last := 0
	for last < min(len(old), len(new))-first && old[len(old)-1-last] == new[len(new)-1-last] {
		last++
	}
	var lines change
	lines = append(lines, marked(" ", strings.Join(old[:first], "\n"))...)
	lines = append(lines, marked("-", strings.Join(old[first:len(old)-last], "\n"))...)
	lines = append(lines, marked("+", strings.Join(new[first:len(new)-last], "\n"))...)
	return append(lines, marked(" ", strings.Join(old[len(old)-last:], "\n"))...)
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func patchedLines(patch string) change {
	return slices.DeleteFunc(splitLines(clean(patch)), func(line string) bool {
		return strings.HasPrefix(line, "*** Begin") || strings.HasPrefix(line, "*** End")
	})
}

func marked(mark, text string) change {
	var lines change
	for _, line := range splitLines(clean(text)) {
		lines = append(lines, mark+line)
	}
	return lines
}

func (c change) summary() string {
	return fmt.Sprintf("Added %s, removed %s", countOf(c.count("+"), "line"), countOf(c.count("-"), "line"))
}

func (c change) count(mark string) int {
	return len(slices.DeleteFunc(slices.Clone(c), func(line string) bool { return !strings.HasPrefix(line, mark) }))
}

func (c change) lines(columns int) []string {
	var lines []string
	for _, line := range c {
		lines = append(lines, changedLine(line, columns-replyWidth-1)...)
	}
	return lines
}

func changedLine(line string, columns int) []string {
	parts := wrap(line, columns)
	for index, part := range parts {
		parts[index] = strings.Repeat(" ", replyWidth) + changeStyle(line).paint(padded(part, columns))
	}
	return parts
}

func changeStyle(line string) style {
	switch {
	case strings.HasPrefix(line, "+"):
		return added
	case strings.HasPrefix(line, "-"):
		return removed
	}
	return dim
}

func countOf(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

func lineCount(text string) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	return strings.Count(strings.TrimSpace(text), "\n") + 1
}
