package main

import (
	"strings"
)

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
	for len(text) > 0 {
		token, width, isStyle, isNewline := nextWidthToken(text)
		text = text[len(token):]
		switch {
		case isNewline:
			w.endWord()
			w.breakLine(w.style)
		case isStyle:
			w.addStyle(token)
		case token == " ":
			w.addText(token, width)
			w.endWord()
		default:
			w.addText(token, width)
		}
	}
	w.endWord()
	return append(w.lines, w.line.String())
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
