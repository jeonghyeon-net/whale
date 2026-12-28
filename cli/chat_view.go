package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var spinner = []rune("·✢✳✶✻✽✻✶✳✢")

var verbs = []string{"Diving", "Surfacing", "Swimming", "Drifting", "Breaching", "Singing", "Sounding", "Cruising", "Spouting", "Migrating"}

func (c *chat) view(columns, rows int) block {
	var view block
	view.addPart(c.feed.view(columns))
	if status := c.status(columns); len(status) > 0 {
		view.addPart(append(status, c.feed.belowStatus(columns)...))
	} else {
		view.addPart(c.feed.todoLines(columns))
	}
	view.addPart(c.feed.waitingLines(columns))
	if len(c.feed.entries) > 0 {
		view.add("")
	}
	if preview := c.attached.previewLines(c.editor.String(), columns); len(preview) > 0 {
		view.add("")
		view.add(preview...)
	}
	if last := len(c.pickers) - 1; last >= 0 {
		view.add(accent.paint(strings.Repeat("─", columns)))
		view.addWithCursor(c.pickers[last].view(columns, rows/2))
	} else {
		c.addInput(&view, columns, rows)
	}
	view.keepLast(rows - 1)
	return view
}

func (b *block) addPart(lines []string) {
	if len(lines) > 0 {
		b.add("")
		b.add(lines...)
	}
}

func (c *chat) addInput(view *block, columns, rows int) {
	view.add(dim.paint(strings.Repeat("─", columns)))
	typed := c.editor.view(columns-2, rows/3+1)
	if c.editor.String() == "" {
		typed.lines[0] = dim.paint(cut(c.placeholder(), columns-2))
	}
	typed.lines = hang(typed.lines, "❯ ", "  ")
	typed.column += 2
	view.addWithCursor(typed)
	view.add(dim.paint(strings.Repeat("─", columns)))
	if c.showsKeys {
		view.add(dim.paintAll(keyHelp)...)
		return
	}
	if len(c.suggested.choices) > 0 {
		view.add(c.suggested.view(columns, max(rows/3, 1))...)
		return
	}
	view.add(dim.paint("  " + shorten(c.footer(), columns-2)))
}

func (c *chat) placeholder() string {
	switch {
	case len(c.feed.waiting) > 0:
		return "↑ edit queue · ctrl+enter send now · ? shortcuts"
	}
	return "Message whale · ? shortcuts"
}

func (c *chat) status(columns int) []string {
	frame := accent.paint(string(spinner[time.Now().UnixMilli()/120%int64(len(spinner))]))
	started := c.feed.turn.started
	switch {
	case c.isLeaving:
		return nil
	case c.busy != "":
		return []string{frame + " " + accent.paint(strings.ToUpper(c.busy[:1])+c.busy[1:]+"…")}
	case c.feed.problem != "":
		return hang(wrapWords(red.paint(clean(c.feed.problem)), columns-2), frame+" ", "  ")
	case !started.IsZero():
		verb := verbs[started.Unix()%int64(len(verbs))]
		return []string{frame + " " + accent.paint(verb+"…") + dim.paint(" ("+c.progress()+")")}
	case len(c.feed.subagents) > 0:
		return []string{frame + " " + accent.paint("Waiting for agents…")}
	}
	return nil
}

func (c *chat) progress() string {
	parts := []string{elapsed(c.feed.turn.started)}
	if tokens := c.feed.turn.outputTokens; tokens > 0 {
		parts = append(parts, "↓ "+inThousands(tokens)+" tokens")
	}
	return strings.Join(append(parts, "esc to interrupt"), " · ")
}

func (c *chat) footer() string {
	directory := shortPath(c.launch.options.Home, c.launch.options.Directory)
	switch {
	case c.isLeaving:
		return "Press Ctrl-C again to exit"
	case c.feed.results != nil:
		return "Showing everything · ctrl+o to toggle"
	case c.lead == nil:
		return directory
	}
	used := c.feed.tokens
	parts := []string{c.lead.Route().String(), fmt.Sprintf("context %s/%s", inThousands(used.context), inThousands(c.lead.ContextTokens()))}
	if used.input > 0 {
		parts = append(parts, fmt.Sprintf("cache %d%%", used.cached*100/used.input))
	}
	if c.lead.AreJobsRunning() {
		parts = append(parts, "jobs running")
	}
	if c.lead.IsPursuingGoal() {
		parts = append(parts, "goal active")
	}
	return strings.Join(append(parts, directory), " · ")
}

func shortPath(home, path string) string {
	if path == home || strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return filepath.Join("~", path[len(home):])
	}
	return path
}
