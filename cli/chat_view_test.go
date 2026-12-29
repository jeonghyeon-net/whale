package main

import (
	"strings"
	"testing"
)

func TestStartupShowsOnlyTheCharacter(t *testing.T) {
	c := chatIn(t)
	c.busy = say.busyStarting
	shown := visible(c.view(80, 24).lines)
	want(t, strings.HasPrefix(shown, "╭─ Whale-chan ─"), true)
	want(t, strings.Contains(shown, "❯"), false)
}

func TestTheViewFitsEveryTerminal(t *testing.T) {
	inColor(t)
	for _, name := range []string{"en", "ko", "ja", "zh-Hans"} {
		speak(t, name)
		wantViewFits(t, 9)
		wantViewFits(t, 12)
		wantViewFits(t, 20)
		wantViewFits(t, 79)
	}
}

func wantViewFits(t *testing.T, columns int) {
	t.Helper()
	c := chatIn(t)
	c.showsKeys = true
	for _, busy := range []string{say.busyStarting, say.busyCopying, ""} {
		c.busy = busy
		view := c.view(columns, 40)
		wantFits(t, columns, view.lines...)
		want(t, view.column <= columns && view.row < len(view.lines), true)
	}
}

func TestTheFooterShowsTheCacheRate(t *testing.T) {
	c := chatIn(t)
	c.lead = startLead(t, c)
	c.feed.tokens = {context: 1200, input: 4000, cached: 3000}
	want(t, strings.HasPrefix(c.footer(), "test/fake · ctx 1.2k/100.0k · cache 75% · "), true)
}
