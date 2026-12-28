package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var spinner = []rune("·∘○◌○∘·")

var whaleMoments = []string{
	"snacking on rice",
	"swishing her tail",
	"pretending to think",
	"counting rice grains",
	"hiding in a rice bowl",
	"avoiding work",
	"snoozing for a second",
	"nibbling a rice ball",
	"floating around",
	"pouting cutely",
	"flicking her fin ears",
	"plotting a snack",
	"begging for rice",
	"daydreaming of lunch",
	"doing her best",
}

var startupMoments = []string{
	"is still half asleep",
	"is looking for her slippers",
	"is warming up the rice",
	"is stretching her tail",
	"is fixing her maid headband",
	"is finally getting up",
}

func (c *chat) view(columns, rows int) block {
	var view block
	if !c.isLeaving && len(c.pickers) == 0 && (c.busy == startingUp || (c.lead == nil && c.busy != "")) {
		c.addStartup(&view, columns)
		view.keepLast(rows - 1)
		return view
	}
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
	if columns < 12 {
		c.addPlainInput(view, columns, rows)
		return
	}
	inner := columns - 6
	typed := c.editor.view(inner, rows/3+1)
	if c.editor.String() == "" {
		typed.lines[0] = dim.paint(cut(c.placeholder(), inner))
	}
	card := block{row: 1 + typed.row, column: 4 + typed.column}
	card.add(cardTop(columns, "whale"))
	for index, line := range typed.lines {
		lead := "  "
		if index == 0 {
			lead = accent.paint("❯ ")
		}
		card.add(rule.paint("│") + " " + lead + padded(line, inner) + " " + rule.paint("│"))
	}
	card.add(cardBottom(columns, c.footer()))
	view.addWithCursor(card)
	if c.showsKeys {
		view.add(dim.paintAll(keyHelp)...)
		return
	}
	if len(c.suggested.choices) > 0 {
		view.add(c.suggested.view(columns, max(rows/3, 1))...)
		return
	}
}

func (c *chat) addPlainInput(view *block, columns, rows int) {
	view.add(rule.paint(strings.Repeat("─", columns)))
	typed := c.editor.view(max(columns-2, 1), rows/3+1)
	if c.editor.String() == "" {
		typed.lines[0] = dim.paint(cut(c.placeholder(), max(columns-2, 1)))
	}
	typed.lines = hang(typed.lines, accent.paint("❯ "), "  ")
	typed.column += 2
	view.addWithCursor(typed)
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
		return "↑ edit queue · ctrl+enter / ctrl+x ctrl+s send · ?"
	}
	return "Tell Whale-chan · ? shortcuts"
}

func (c *chat) status(columns int) []string {
	frame := aqua.paint(string(spinner[time.Now().UnixMilli()/160%int64(len(spinner))]))
	started := c.feed.turn.started
	switch {
	case c.isLeaving:
		return nil
	case c.busy != "":
		return []string{frame + " " + accent.paint(whaleBusy(c.busy)+"…")}
	case c.feed.problem != "":
		return hang(wrapWords(red.paint(clean(c.feed.problem)), columns-2), frame+" ", "  ")
	case !started.IsZero():
		moment := whaleMoments[started.Unix()%int64(len(whaleMoments))]
		return []string{frame + " " + accent.paint("Whale-chan is "+moment+"…") + dim.paint(" ("+c.progress()+")")}
	case len(c.feed.subagents) > 0:
		return []string{frame + " " + accent.paint("Whale-chan is waiting for her helpers…")}
	}
	return nil
}

func whaleBusy(busy string) string {
	switch busy {
	case startingUp:
		return "Whale-chan is rubbing her eyes awake"
	case "signing in":
		return "Whale-chan is showing her ID"
	case "summarizing the conversation":
		return "Whale-chan is writing a little diary"
	case "loading models":
		return "Whale-chan is browsing the menu"
	case "changing the model":
		return "Whale-chan is trying a new look"
	case "running the command":
		return "Whale-chan is tinkering"
	case "copying":
		return "Whale-chan is jotting it down"
	case "asking each account":
		return "Whale-chan is asking around"
	default:
		return "Whale-chan is " + busy
	}
}

func (c *chat) addStartup(view *block, columns int) {
	frame := aqua.paint(string(spinner[time.Now().UnixMilli()/160%int64(len(spinner))]))
	line := ""
	if c.busy == startingUp {
		moment := startupMoments[time.Now().UnixMilli()/1600%int64(len(startupMoments))]
		line = "Whale-chan " + moment + "…"
	} else {
		line = whaleBusy(c.busy) + "…"
	}
	status := frame + " " + accent.paint(line)
	if columns < 20 {
		view.add(status)
		return
	}
	card := block{row: 1, column: 4}
	card.add(cardTop(columns, "whale"))
	card.add(rule.paint("│ ") + padded("  "+status, columns-4) + rule.paint(" │"))
	card.add(cardBottom(columns, ""))
	view.addWithCursor(card)
}

func (c *chat) progress() string {
	return elapsed(c.feed.turn.started) + " · esc to interrupt"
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
	parts := []string{c.lead.Route().String(), fmt.Sprintf("ctx %s/%s", inThousands(used.context), inThousands(c.lead.ContextTokens()))}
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
