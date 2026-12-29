package main

import (
	"strings"
	"time"
)

func (c *chat) addInput(view *block, columns, rows int) {
	if c.showsKeys {
		view.add(dim.paintAll(keyHelpLines(columns))...)
	}
	view.addWithCursor(c.inputCard(columns, rows))
	if !c.showsKeys && len(c.suggested.choices) > 0 {
		view.add(c.suggested.view(columns, max(rows/3, 1))...)
	}
}

func (c *chat) inputCard(columns, rows int) block {
	if columns < narrowestCard {
		return c.typedText(columns-2, rows)
	}
	typed := c.typedText(columns-cardFrameColumn, rows)
	return {lines: card(columns, typed.lines, c.footer()), row: typed.row + 1, column: typed.column + cardTextColumn}
}

func (c *chat) typedText(columns, rows int) block {
	typed := c.editor.view(columns, rows/3+1)
	if c.editor.String() == "" {
		typed.lines[0] = dim.paint(cut(c.placeholder(), columns))
	}
	return {lines: hang(typed.lines, accent.paint("❯ "), "  "), row: typed.row, column: typed.column + 2}
}

func (c *chat) placeholder() string {
	if len(c.feed.waiting) > 0 {
		return say.placeholderQueued
	}
	now := time.Now().In(zone)
	return rotating(placeholdersAt(now.Hour()), c.seed, sinceEpoch(now), placeholderInterval)
}

func keyHelpLines(columns int) []string {
	return wrapWords(markMascot(strings.Trim(say.keyHelp, "\n")), columns)
}
