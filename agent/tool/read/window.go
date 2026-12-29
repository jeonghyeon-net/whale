package read

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

type window struct {
	firstLine    int
	maxLines     int
	maxBytes     int
	currentLine  int
	lineStart    int
	textStart    int
	isInsideLine bool
	isFull       bool
	isLineCut    bool
	shown        []byte
}

func newWindow(offset, limit, maxBytes int) *window {
	return {firstLine: max(offset, 1), maxLines: cmp.Or(max(limit, 0), math.MaxInt), maxBytes: maxBytes}
}

func (w *window) readFrom(lines *bufio.Reader) error {
	part, hasMore, err := lines.ReadLine()
	if err != nil {
		return err
	}
	if bytes.IndexByte(part, 0) >= 0 {
		return errors.New("this is a binary file")
	}
	if !w.isInsideLine {
		w.startLine()
	}
	if w.currentLine >= w.firstLine && !w.isFull {
		w.add(part, hasMore)
	}
	w.isInsideLine = hasMore
	return nil
}

func (w *window) startLine() {
	w.currentLine++
	w.isFull = w.currentLine-w.firstLine >= w.maxLines
	if w.currentLine < w.firstLine || w.isFull {
		return
	}
	w.lineStart = len(w.shown)
	w.shown = fmt.Appendf(w.shown, "%d: ", w.currentLine)
	w.textStart = len(w.shown)
}

func (w *window) add(part []byte, hasMore bool) {
	w.shown = append(w.shown, part...)
	if len(w.shown) > w.maxBytes {
		w.isFull = true
		w.dropLastLine()
	} else if !hasMore {
		w.shown = append(w.shown, '\n')
	}
}

func (w *window) dropLastLine() {
	if w.lineStart > 0 {
		w.shown = w.shown[:w.lineStart]
		return
	}
	w.isLineCut = true
	end := max(w.maxBytes, w.textStart)
	for end > w.textStart && !utf8.RuneStart(w.shown[end]) {
		end--
	}
	w.shown = w.shown[:end]
}

func (w *window) text() (string, error) {
	text, err := w.plainText()
	if err == nil && !utf8.Valid(w.shown) {
		text += "\n(This file is not UTF-8, so some letters are broken here. Read it with iconv in bash, and keep its encoding when writing.)"
	}
	return text, err
}

func (w *window) plainText() (string, error) {
	if w.isLineCut {
		return fmt.Sprintf("%s\n\n(%s)", w.shown, w.cutNotice()), nil
	}
	if w.isFull {
		return fmt.Sprintf("%s\n(More lines follow. Use offset=%d to continue.)", w.shown, w.currentLine), nil
	}
	if w.firstLine > max(w.currentLine, 1) {
		return "", fmt.Errorf("offset %d is past the end of the file (%d lines)", w.firstLine, w.currentLine)
	}
	return fmt.Sprintf("%s\n(End of file, %d lines)", w.shown, w.currentLine), nil
}

func (w *window) cutNotice() string {
	line, size := w.currentLine, len(w.shown)-w.textStart
	return fmt.Sprintf("Line %d is cut after %d bytes. Read its rest with bash: sed -n %dp FILE | tail -c +%d. Use offset=%d to continue after it.", line, size, line, size+1, line+1)
}
