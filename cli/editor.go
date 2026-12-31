package main

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type editor struct {
	text    []rune
	cursor  int
	history []string
	shown   int
	draft   string
}

func (e *editor) String() string { return string(e.text) }

func (e *editor) set(text string) {
	e.text = []rune(text)
	e.cursor = len(e.text)
}

func (e *editor) take() string {
	text := e.String()
	e.set("")
	if strings.TrimSpace(text) != "" {
		e.remember(text)
	}
	return text
}

func (e *editor) remember(text string) {
	e.history = append(e.history, text)
	e.shown = len(e.history)
}

func (e *editor) press(pressed key) {
	switch pressed.name {
	case keyText, keyPaste:
		e.insert(clean(pressed.text))
	case keyNewline:
		e.insert("\n")
	case keyUp:
		e.up()
	case keyDown:
		e.down()
	case keyLeft, keyRight, keyWordLeft, keyWordRight, keyHome, keyEnd:
		e.cursor = e.target(pressed.name)
	case keyBackspace:
		e.deleteTo(e.previous())
	case keyDelete:
		e.deleteTo(e.target(keyRight))
	case keyDeleteWord:
		e.deleteTo(e.target(keyWordLeft))
	case keyDeleteToStart:
		e.deleteTo(e.target(keyHome))
	case keyDeleteToEnd:
		e.deleteTo(e.target(keyEnd))
	}
}

func (e *editor) previous() int {
	before := string(e.text[:e.cursor])
	attached := placeholder.FindAllStringIndex(before, -1)
	if len(attached) > 0 && attached[len(attached)-1][1] == len(before) {
		return utf8.RuneCountInString(before[:attached[len(attached)-1][0]])
	}
	return e.target(keyLeft)
}

func (e *editor) insert(text string) {
	added := []rune(text)
	e.text = slices.Insert(e.text, e.cursor, added...)
	e.cursor += len(added)
}

func (e *editor) deleteTo(target int) {
	start, end := min(e.cursor, target), max(e.cursor, target)
	e.text = slices.Delete(e.text, start, end)
	e.cursor = start
}

func (e *editor) target(move keyName) int {
	switch move {
	case keyLeft:
		return e.scan(-1, func(at int) bool { return at < len(e.text) && runeWidth(e.text[at]) == 0 })
	case keyRight:
		return e.scan(1, func(at int) bool { return at < len(e.text) && runeWidth(e.text[at]) == 0 })
	case keyWordLeft:
		return e.scan(-1, func(at int) bool { return !e.isWordStart(at) })
	case keyWordRight:
		return e.scan(1, func(at int) bool { return !e.isWordStart(at) })
	case keyHome:
		return e.lineStart()
	}
	return e.lineEnd()
}

func (e *editor) scan(step int, isInside func(at int) bool) int {
	at := e.cursor + step
	for at > 0 && at < len(e.text) && isInside(at) {
		at += step
	}
	return max(0, min(at, len(e.text)))
}

func (e *editor) isWordStart(at int) bool {
	return !unicode.IsSpace(e.text[at]) && unicode.IsSpace(e.text[at-1])
}

func (e *editor) lineStart() int {
	at := e.cursor
	for at > 0 && e.text[at-1] != '\n' {
		at--
	}
	return at
}

func (e *editor) lineEnd() int {
	at := e.cursor
	for at < len(e.text) && e.text[at] != '\n' {
		at++
	}
	return at
}

func (e *editor) up() {
	start := e.lineStart()
	if start == 0 {
		e.showHistory(e.shown - 1)
		return
	}
	column := e.cursor - start
	e.cursor = start - 1
	e.cursor = min(e.lineStart()+column, start-1)
}

func (e *editor) down() {
	end := e.lineEnd()
	if end == len(e.text) {
		e.showHistory(e.shown + 1)
		return
	}
	column := e.cursor - e.lineStart()
	e.cursor = end + 1
	e.cursor = min(end+1+column, e.lineEnd())
}

func (e *editor) showHistory(index int) {
	if index < 0 || index > len(e.history) {
		return
	}
	if e.shown == len(e.history) {
		e.draft = e.String()
	}
	e.shown = index
	if index == len(e.history) {
		e.set(e.draft)
		return
	}
	e.set(e.history[index])
}

func (e *editor) view(columns, maxRows int) block {
	columns = max(columns, 1)
	maxRows = max(maxRows, 1)
	all := string(e.text)
	var before, lines []string
	if e.cursor == len(e.text) {
		before = wrapLines(all, columns)
		lines = before
	} else {
		before = wrapLines(string(e.text[:e.cursor]), columns)
		lines = wrapLines(all, columns)
	}
	row := len(before) - 1
	column := textWidth(before[row])
	if column == columns {
		row, column = row+1, 0
	}
	if row == len(lines) {
		lines = append(lines, "")
	}
	first := max(0, min(row-maxRows/2, len(lines)-maxRows))
	return {lines: lines[first:min(first+maxRows, len(lines))], row: row - first, column: column}
}

func wrapLines(text string, columns int) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		lines = append(lines, wrap(line, columns)...)
	}
	return lines
}
