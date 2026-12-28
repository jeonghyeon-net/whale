package read

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"strings"
)

const (
	defaultLines  = 2000
	maxShownBytes = 50 << 10
	maxLineBytes  = 2000
)

type window struct {
	firstLine    int
	maxLines     int
	currentLine  int
	shownLines   int
	isInsideLine bool
	isFull       bool
	shown        strings.Builder
}

func newWindow(offset, limit int) *window {
	return {firstLine: max(offset, 1), maxLines: cmp.Or(max(limit, 0), defaultLines)}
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
		w.add(part)
	}
	w.isInsideLine = hasMore
	return nil
}

func (w *window) add(line []byte) {
	w.currentLine++
	if w.currentLine < w.firstLine {
		return
	}
	line = shorten(line)
	if w.shownLines == w.maxLines || w.shown.Len()+len(line) > maxShownBytes {
		w.isFull = true
		return
	}
	fmt.Fprintf(&w.shown, "%d: %s\n", w.currentLine, line)
	w.shownLines++
}

func shorten(line []byte) []byte {
	if len(line) <= maxLineBytes {
		return line
	}
	return append(bytes.ToValidUTF8(line[:maxLineBytes], nil), "... (line cut)"...)
}

func (w *window) text() (string, error) {
	if w.isFull {
		return fmt.Sprintf("%s\n(More lines follow. Use offset=%d to continue.)", w.shown.String(), w.currentLine), nil
	}
	if w.firstLine > max(w.currentLine, 1) {
		return "", fmt.Errorf("offset %d is past the end of the file (%d lines)", w.firstLine, w.currentLine)
	}
	return fmt.Sprintf("%s\n(End of file, %d lines)", w.shown.String(), w.currentLine), nil
}
