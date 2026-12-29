package main

import "strings"

type wrapper struct {
	columns     int
	breaksWords bool
	lines       []string
	line        strings.Builder
	lineWidth   int
	word        strings.Builder
	wordWidth   int
	style       string
	wordStyle   string
}

func wrap(text string, columns int) []string { return wrapText(text, columns, true) }

func wrapWords(text string, columns int) []string { return wrapText(text, columns, false) }

func wrapText(text string, columns int, breaksWords bool) []string {
	w := wrapper{columns: max(columns, 1), breaksWords: breaksWords}
	for one := range pieces(text) {
		w.add(one)
	}
	w.endWord()
	return append(w.lines, w.line.String())
}

func (w *wrapper) add(one piece) {
	switch {
	case one.text == "\n":
		w.endWord()
		w.breakLine(w.style)
	case one.isStyle:
		w.addStyle(one.text)
	default:
		w.addText(one.text, one.width)
	}
	if w.breaksWords || one.text == " " {
		w.endWord()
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
	isSpaceAtEnd := !w.breaksWords && text == " " && w.lineWidth+w.wordWidth >= w.columns
	if isSpaceAtEnd {
		return
	}
	if w.lineWidth+w.wordWidth+width > w.columns && w.lineWidth > 0 {
		w.breakLine(w.wordStyle)
	}
	if w.wordWidth > 0 && w.wordWidth+width > w.columns {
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
