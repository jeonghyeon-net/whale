package main

import (
	"regexp"
	"strings"
)

var visiblePart = regexp.MustCompile(`(?s)\x1b\[[0-9;]*m|.`)

type wrapper struct {
	columns   int
	lines     []string
	line      strings.Builder
	lineWidth int
	word      strings.Builder
	wordWidth int
	style     string
	wordStyle string
}

func wrapWords(text string, columns int) []string {
	w := wrapper{columns: max(columns, 1)}
	for _, part := range visiblePart.FindAllString(text, -1) {
		w.add(part)
	}
	w.endWord()
	return append(w.lines, w.line.String())
}

func (w *wrapper) add(part string) {
	switch {
	case part == "\n":
		w.endWord()
		w.breakLine(w.style)
	case len(part) > 1 && part[0] == '\x1b':
		w.addStyle(part)
	case part == " ":
		w.addText(part, 1)
		w.endWord()
	default:
		w.addText(part, textWidth(part))
	}
}

func (w *wrapper) addStyle(sequence string) {
	w.style += sequence
	if sequence == resetStyle {
		w.style = ""
	}
	w.word.WriteString(sequence)
}

func (w *wrapper) addText(text string, width int) {
	isSpaceAtEnd := text == " " && w.lineWidth+w.wordWidth >= w.columns
	if isSpaceAtEnd {
		return
	}
	if w.lineWidth+w.wordWidth+width > w.columns && w.lineWidth > 0 {
		w.breakLine(w.wordStyle)
	}
	if w.wordWidth+width > w.columns {
		w.endWord()
		w.breakLine(w.style)
	}
	w.word.WriteString(text)
	w.wordWidth += width
}

func (w *wrapper) endWord() {
	w.line.WriteString(w.word.String())
	w.lineWidth += w.wordWidth
	w.word.Reset()
	w.wordWidth, w.wordStyle = 0, w.style
}

func (w *wrapper) breakLine(continuedStyle string) {
	line := w.line.String()
	if continuedStyle != "" {
		line += resetStyle
	}
	w.lines = append(w.lines, line)
	w.line.Reset()
	w.line.WriteString(continuedStyle)
	w.lineWidth = 0
}

func hang(lines []string, first, rest string) []string {
	hung := make([]string, len(lines))
	for index, line := range lines {
		hung[index] = rest + line
	}
	if len(hung) > 0 {
		hung[0] = first + lines[0]
	}
	return hung
}
