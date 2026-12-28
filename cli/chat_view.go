package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var spinner = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

func (c *chat) view(columns, rows int) block {
	var view block
	view.add(c.feed.view(columns)...)
	if status := c.status(); status != "" {
		view.add(yellow.paint(shorten(status, columns)))
	}
	if len(view.lines) > 0 || c.feed.last != "" {
		view.lines = append([]string{""}, view.lines...)
	}
	if last := len(c.pickers) - 1; last >= 0 {
		view.addWithCursor(c.pickers[last].view(columns, rows/2))
	} else {
		c.addInput(&view, columns, rows)
	}
	view.keepLast(rows - 1)
	return view
}

func (c *chat) addInput(view *block, columns, rows int) {
	view.add(dim.paint(strings.Repeat("─", columns)))
	typed := c.editor.view(columns-2, rows/3+1)
	for index := range typed.lines {
		typed.lines[index] = "  " + typed.lines[index]
	}
	typed.lines[0] = "›" + typed.lines[0][1:]
	typed.column += 2
	view.addWithCursor(typed)
	view.add(dim.paint(strings.Repeat("─", columns)))
	for _, command := range c.suggestedCommands() {
		view.add("  " + cyan.paint("/"+command.name) + "  " + dim.paint(shorten(command.description, columns-len(command.name)-5)))
	}
	view.add(dim.paint(shorten(c.footer(), columns)))
}

func (c *chat) status() string {
	frame := string(spinner[time.Now().UnixMilli()/spinnerInterval.Milliseconds()%int64(len(spinner))])
	switch {
	case c.isLeaving:
		return "press ctrl-c again to quit"
	case c.busy != "":
		return frame + " " + c.busy
	case c.feed.problem != "":
		return frame + " " + clean(c.feed.problem)
	case !c.feed.turnStarted.IsZero():
		return frame + " working " + elapsed(c.feed.turnStarted) + " · esc to interrupt"
	case len(c.feed.subagents) > 0:
		return frame + " waiting for subagents"
	}
	return ""
}

func (c *chat) footer() string {
	directory := shortPath(c.launch.options.Home, c.launch.options.Directory)
	if c.lead == nil {
		return directory
	}
	parts := []string{c.lead.Route().String(), fmt.Sprintf("context %dk of %dk", c.feed.usedTokens/1000, c.lead.ContextTokens()/1000)}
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
