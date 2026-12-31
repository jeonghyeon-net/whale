package main

import (
	"os"
	"slices"
	"strings"
)

const contextLines = 3

func (f *feed) fileLines(path string) []string { return splitLines(f.fileText(path)) }

func (f *feed) fileText(path string) string {
	if f.isReplaying {
		return ""
	}
	content, err := os.ReadFile(resolve("", f.directory, path))
	if err != nil {
		return ""
	}
	return clean(string(content))
}

func inWholeLines(content, old, new string) (oldLines, newLines []string) {
	at := strings.Index(content, new)
	if at >= 0 && new != "" {
		before, after := content[:at], content[at+len(new):]
		before = before[strings.LastIndexByte(before, '\n')+1:]
		after, _, _ = strings.Cut(after, "\n")
		old, new = before+old+after, before+new+after
	}
	return splitLines(old), splitLines(new)
}

func (f *feed) withPlace(path string, changed change) change {
	return f.withPlaceLines(f.fileLines(path), changed)
}

func (f *feed) withPlaceLines(lines []string, changed change) change {
	return changed.numbered(place(lines, changed.result()))
}

func (c change) result() []string {
	var lines []string
	for _, line := range slices.DeleteFunc(slices.Clone(c), func(one changedLine) bool { return one.mark == removedLine }) {
		lines = append(lines, line.text)
	}
	return lines
}

func place(lines, wanted []string) (number int) {
	if len(wanted) == 0 {
		return 0
	}
	at, last := 0, len(lines)-len(wanted)
	for at <= last && !isSameText(lines[at:at+len(wanted)], wanted) {
		at++
	}
	if at > last {
		return 0
	}
	return at + 1
}

func isSameText(lines, wanted []string) bool {
	last := len(wanted) - 1
	if last == 0 {
		return strings.Contains(lines[0], wanted[0])
	}
	return strings.HasSuffix(lines[0], wanted[0]) && strings.HasPrefix(lines[last], wanted[last]) && slices.Equal(lines[1:last], wanted[1:last])
}

func (c change) numbered(first int) change {
	if first == 0 {
		return c
	}
	before, after := first, first
	for index, line := range c {
		isRemoved := line.mark == removedLine
		c[index].number = after*amount(!isRemoved) + before*amount(isRemoved)
		before += amount(line.mark != addedLine)
		after += amount(!isRemoved)
	}
	return c
}

func amount(isCounted bool) int {
	if isCounted {
		return 1
	}
	return 0
}

func (c change) withContext(lines []string) change {
	result := c.result()
	first := place(lines, result)
	if first == 0 {
		return c
	}
	end := first - 1 + len(result)
	start := max(0, first-1-contextLines)
	above := marked(keptLine, lines[start:first-1]).numbered(start + 1)
	below := marked(keptLine, lines[end:min(len(lines), end+contextLines)]).numbered(end + 1)
	return slices.Concat(above, c, below)
}
