package main

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type mark string

const (
	keptLine    mark = " "
	addedLine   mark = "+"
	removedLine mark = "-"
	headerLine  mark = "*"
)

type changedLine struct {
	number int
	mark   mark
	text   string
}

type change []changedLine

func (f *feed) readChange(call session.ToolCall) change {
	switch call.Name {
	case "edit":
		var arguments struct {
			Path string `json:"file_path"`
			Old  string `json:"old_string"`
			New  string `json:"new_string"`
		}
		if err := json.Unmarshal([]byte(call.Arguments), &arguments); err != nil {
			return nil
		}
		content := f.fileText(arguments.Path)
		fileLines := splitLines(content)
		lines := editedLines(inWholeLines(content, clean(arguments.Old), clean(arguments.New)))
		return f.withPlaceLines(fileLines, lines).withContext(fileLines)
	case "apply_patch":
		var arguments struct {
			Input string `json:"input"`
		}
		if err := json.Unmarshal([]byte(call.Arguments), &arguments); err != nil {
			return nil
		}
		return f.patchedLines(arguments.Input)
	}
	return nil
}

func editedLines(old, new []string) change {
	first := 0
	for first < min(len(old), len(new)) && old[first] == new[first] {
		first++
	}
	last := 0
	for last < min(len(old), len(new))-first && old[len(old)-1-last] == new[len(new)-1-last] {
		last++
	}
	return slices.Concat(marked(keptLine, old[:first]), marked(removedLine, old[first:len(old)-last]),
		marked(addedLine, new[first:len(new)-last]), marked(keptLine, old[len(old)-last:]))
}

func marked(mark mark, lines []string) change {
	var changed change
	for _, line := range lines {
		changed = append(changed, {mark: mark, text: strings.Clone(line)})
	}
	return changed
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(clean(text), "\n"), "\n")
}

func (c change) summary() string {
	added, removed := c.count(addedLine), c.count(removedLine)
	switch {
	case added+removed == 0:
		return fmt.Sprintf(say.changedFiles, say.files.of(max(1, c.count(headerLine))))
	case removed == 0:
		return fmt.Sprintf(say.changeAdded, say.lines.of(added))
	case added == 0:
		return fmt.Sprintf(say.changeRemoved, say.lines.of(removed))
	}
	return fmt.Sprintf(say.changeBoth, say.lines.of(added), say.lines.of(removed))
}

func (c change) count(mark mark) int {
	return len(slices.DeleteFunc(slices.Clone(c), func(line changedLine) bool { return line.mark != mark }))
}

func (c change) lines(columns int) []string {
	width := 0
	for _, line := range c {
		width = max(width, len(line.shownNumber()))
	}
	var lines []string
	for _, line := range c {
		lines = append(lines, line.draw(width, columns-replyWidth)...)
	}
	return lines
}

func (l changedLine) shownNumber() string {
	if l.number == 0 {
		return ""
	}
	return fmt.Sprint(l.number, " ")
}

func (l changedLine) draw(numberWidth, columns int) []string {
	margin := strings.Repeat(" ", replyWidth)
	if l.mark == headerLine {
		return {margin + bold.paint(cut(l.text, columns))}
	}
	number := fmt.Sprintf("%*s", numberWidth, l.shownNumber())
	parts := hang(wrap(l.text, columns-numberWidth-2), number+string(l.mark)+" ", strings.Repeat(" ", numberWidth+2))
	for index, part := range parts {
		parts[index] = margin + l.style().paint(padded(part, columns))
	}
	return parts
}

func (l changedLine) style() style {
	switch l.mark {
	case addedLine:
		return added
	case removedLine:
		return removed
	}
	return dim
}
