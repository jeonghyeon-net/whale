package web_fetch

import (
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxShownDepth = 8

type writer struct {
	target    io.Writer
	err       error
	buffer    []byte
	isStarted bool
	hasText   bool
	hasSpace  bool
	breaks    int
	heading   string
	bullet    string
	quotes    int
	lists     lists
	link      link
	code      code
	fence     fence
	row       row
}

func (w *writer) write(text string) {
	w.buffer = append(w.buffer, text...)
	if len(w.buffer) >= bufferBytes {
		w.flush()
	}
}

func (w *writer) flush() {
	if w.err == nil {
		_, w.err = w.target.Write(w.buffer)
	}
	w.buffer = w.buffer[:0]
}

func (w *writer) finish() {
	w.endRow()
	w.endLink()
	w.endCode()
	w.endPreformatted()
	w.flush()
}

func (w *writer) addText(text string) {
	if text == "" {
		return
	}
	if w.fence.isInside {
		w.addPreformatted(text)
		return
	}
	if w.row.isInCell {
		text = strings.ReplaceAll(text, "|", `\|`)
	}
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	w.hasSpace = w.hasSpace || unicode.IsSpace(first)
	for word := range strings.FieldsSeq(text) {
		w.addWord(word)
		w.hasSpace = true
	}
	w.hasSpace = unicode.IsSpace(last)
}

func (w *writer) addWord(word string) {
	w.startCells()
	if w.breaks > 0 || !w.isStarted {
		w.startLine()
	}
	if w.hasSpace {
		w.write(" ")
		w.hasSpace = false
	}
	w.openLink()
	w.openCode()
	w.write(word)
	w.hasText = true
}
