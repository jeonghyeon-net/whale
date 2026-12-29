package main

import "strings"

func (c *chat) view(columns, rows int) block {
	var view block
	if !c.isLeaving && len(c.pickers) == 0 && (c.isStarting() || c.lead == nil && c.busy != "") {
		view.add(c.startupCard(columns)...)
		view.row, view.column = min(1, len(view.lines)-1), min(cardTextColumn+2, columns)
	} else {
		c.addConversation(&view, columns)
		c.addAsked(&view, columns, rows)
	}
	view.keepLast(rows - 1)
	return view
}

func (c *chat) addConversation(view *block, columns int) {
	view.addPart(c.feed.view(columns))
	status := c.status(columns)
	if len(status) > 0 {
		view.addPart(append(status, c.feed.belowStatus(columns)...))
	} else {
		view.addPart(c.feed.todoLines(columns))
	}
	view.addPart(c.feed.waitingLines(columns))
	if len(c.feed.entries) > 0 {
		view.add("")
	}
}

func (c *chat) addAsked(view *block, columns, rows int) {
	last := len(c.pickers) - 1
	if last < 0 {
		view.addPart(c.attached.captions(c.editor.String(), columns))
		c.addInput(view, columns, rows)
		return
	}
	view.add(accent.paint(strings.Repeat("─", columns)))
	view.addWithCursor(c.pickers[last].view(columns, rows/2))
}

func (b *block) addPart(lines []string) {
	if len(lines) > 0 {
		b.add("")
		b.add(lines...)
	}
}
