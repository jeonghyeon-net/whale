package main

import "github.com/jeonghyeon-net/whale/agent/session"

type entryKind string

const (
	answerEntry  entryKind = "answer"
	toolEntry    entryKind = "tool"
	userEntry    entryKind = "user"
	noteEntry    entryKind = "note"
	replyEntry   entryKind = "reply"
	welcomeEntry entryKind = "welcome"
)

type entry struct {
	hasGap bool
	draw   func(frame) []string
}

type frame struct {
	columns int
	results map[session.ToolCallID]string
}

func (f *feed) add(kind entryKind, draw func(frame) []string) {
	isAttached := kind == replyEntry || kind == answerEntry && f.isAnswering
	f.entries = append(f.entries, {hasGap: len(f.entries) > 0 && !isAttached, draw: draw})
	f.isAnswering = kind == answerEntry
}

func (f *feed) takeNew(columns int, isEverything bool) []string {
	if isEverything {
		f.shown = 0
	}
	lines := drawEntries(f.entries[f.shown:], {columns: columns, results: f.results})
	f.shown = len(f.entries)
	return lines
}

func drawEntries(entries []entry, shown frame) []string {
	var lines []string
	for _, one := range entries {
		lines = append(lines, one.lines(shown)...)
	}
	return lines
}

func (e entry) lines(shown frame) []string {
	if e.hasGap {
		return append([]string{""}, e.draw(shown)...)
	}
	return e.draw(shown)
}
