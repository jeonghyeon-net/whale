package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type block struct {
	lines       []string
	row, column int
}

func (b *block) add(lines ...string) {
	b.lines = append(b.lines, lines...)
}

func (b *block) addWithCursor(added block) {
	b.row, b.column = len(b.lines)+added.row, added.column
	b.add(added.lines...)
}

func (b *block) keepLast(rows int) {
	extra := max(0, len(b.lines)-rows)
	b.lines, b.row = b.lines[extra:], max(0, b.row-extra)
}

type display struct {
	output io.Writer
	shown  block
}

const clearEverything = "\x1b[2J\x1b[3J\x1b[H"

func (d *display) draw(finished []string, live block, isRedraw bool) error {
	isSame := live.row == d.shown.row && live.column == d.shown.column && slices.Equal(live.lines, d.shown.lines)
	switch {
	case isRedraw:
		return d.write(clearEverything, finished, live)
	case len(finished) == 0 && isSame:
		return nil
	}
	return d.write("\r"+up(d.shown.row)+"\x1b[J", finished, live)
}

func (d *display) write(erase string, finished []string, live block) error {
	d.shown = live
	_, err := io.WriteString(d.output, "\x1b[?2026h"+erase+strings.Join(slices.Concat(finished, live.lines), "\n")+
		"\r"+up(len(live.lines)-1-live.row)+right(live.column)+"\x1b[?2026l")
	return err
}

func up(rows int) string {
	if rows <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[%dA", rows)
}

func right(columns int) string {
	if columns <= 0 {
		return ""
	}
	return fmt.Sprintf("\x1b[%dC", columns)
}
