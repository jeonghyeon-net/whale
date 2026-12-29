package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var spinner = []rune("·∙•∙")

func (c *chat) status(columns int) []string {
	started := c.feed.turn.started
	switch {
	case c.isLeaving:
		return nil
	case c.busy != "":
		return {working(c.busy+"…", "", columns)}
	case c.feed.problem != "":
		return hang(wrapWords(red.paint(clean(c.feed.problem)), columns-2), spinning()+" ", "  ")
	case !started.IsZero():
		moment := rotating(say.activeMoments, c.seed^uint64(started.UnixNano()), time.Since(started), momentInterval)
		return {working(fmt.Sprintf(say.active, moment), " ("+elapsed(started)+" · "+say.progressSuffix+")", columns)}
	case len(c.feed.subagents) > 0:
		return {working(say.waitHelpers, "", columns)}
	}
	return nil
}

func working(text, detail string, columns int) string {
	return cut(spinning()+" "+accent.paint(markMascot(text))+dim.paint(detail), columns)
}

func spinning() string {
	frame := time.Now().UnixMilli() / spinnerInterval.Milliseconds() % int64(len(spinner))
	return aqua.paint(string(spinner[frame]))
}

func (c *chat) startupCard(columns int) []string {
	text := c.busy + "…"
	if c.isStarting() {
		text = fmt.Sprintf(say.startup, rotating(say.startupMoments, c.seed, sinceEpoch(time.Now()), startupInterval))
	}
	if columns < narrowestCard {
		return {working(text, "", columns)}
	}
	return card(columns, []string{"  " + working(text, "", columns-cardFrameColumn)}, "")
}

func (c *chat) footer() string {
	directory := shortPath(c.launch.options.Home, c.launch.options.Directory)
	switch {
	case c.isLeaving:
		return say.footerLeaving
	case c.feed.results != nil:
		return say.footerShowing
	case c.lead == nil:
		return directory
	}
	used := c.feed.tokens
	parts := []string{c.lead.Route().String(), fmt.Sprintf(say.footerCtx, inThousands(used.context), inThousands(c.lead.ContextTokens()))}
	if used.input > 0 {
		parts = append(parts, fmt.Sprintf(say.footerCache, used.cached*100/used.input))
	}
	if c.lead.AreJobsRunning() {
		parts = append(parts, say.footerJobs)
	}
	if c.lead.IsPursuingGoal() {
		parts = append(parts, say.footerGoal)
	}
	return strings.Join(append(parts, directory), " · ")
}

func shortPath(home, path string) string {
	if path == home || strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return filepath.Join("~", path[len(home):])
	}
	return path
}
