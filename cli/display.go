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
	output  io.Writer
	columns int
	shown   block
}

func (d *display) draw(finished string, live block, columns int) error {
	if finished == "" && columns == d.columns && live.row == d.shown.row && live.column == d.shown.column && slices.Equal(live.lines, d.shown.lines) {
		return nil
	}
	frame := "\x1b[?2026h\r" + up(d.shown.rowsAboveCursor(columns)) + "\x1b[J" + finished + strings.Join(live.lines, "\n") +
		"\r" + up(len(live.lines)-1-live.row) + right(live.column) + "\x1b[?2026l"
	d.shown, d.columns = live, columns
	_, err := io.WriteString(d.output, frame)
	return err
}

func (b block) rowsAboveCursor(columns int) int {
	rows := 0
	for _, line := range b.lines[:min(b.row, len(b.lines))] {
		rows += max(1, (textWidth(line)+columns-1)/columns)
	}
	return rows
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
