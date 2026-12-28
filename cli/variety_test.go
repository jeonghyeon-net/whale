package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestShuffledIsDeterministicAndPreservesItems(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6}
	first := shuffled(items, 42)
	second := shuffled(items, 42)
	if !slices.Equal(first, second) || len(first) != len(items) {
		t.Fatalf("not deterministic: %v vs %v", first, second)
	}
	slices.Sort(first)
	if !slices.Equal(first, items) {
		t.Fatalf("items changed: %v", first)
	}
	if slices.Equal(items, shuffled(items, 99)) {
		t.Fatal("different seeds produced the same order")
	}
}

func TestRunningToolTextRotates(t *testing.T) {
	if got := runningToolText(0); got != trLines("running_phrases")[0]+"… " {
		t.Fatalf("got %q", got)
	}
	if got := runningToolText(2600 * time.Millisecond); got != trLines("running_phrases")[1]+"… " {
		t.Fatalf("got %q", got)
	}
	if got := runningToolText(-time.Second); got != trLines("running_phrases")[0]+"… " {
		t.Fatalf("got %q", got)
	}
}

func TestFinishLineKeepsDurationAndFlavor(t *testing.T) {
	line := finishLine(12 * time.Second)
	if !strings.HasPrefix(line, "✻ Whale-chan finished in 12s") {
		t.Fatalf("got %q", line)
	}
}

func TestPlaceholderAlwaysKeepsShortcutHint(t *testing.T) {
	c := &chat{feed: newFeed(".")}
	if got := c.placeholder(); !strings.Contains(got, "? shortcuts") {
		t.Fatalf("got %q", got)
	}
	c.feed.waiting = []string{"queued"}
	if got := c.placeholder(); !strings.Contains(got, "ctrl+enter steer now") {
		t.Fatalf("got %q", got)
	}
}

func TestPlaceholdersChangeWithTimeOfDay(t *testing.T) {
	if got := placeholdersAt(23); len(got) == 0 || got[0] != trLines("placeholder_night")[0] {
		t.Fatalf("night got %v", got)
	}
	if got := placeholdersAt(3); len(got) == 0 || got[0] != trLines("placeholder_night")[0] {
		t.Fatalf("early morning got %v", got)
	}
	if got := placeholdersAt(7); len(got) == 0 || got[0] != trLines("placeholder_morning")[0] {
		t.Fatalf("morning got %v", got)
	}
	if got := placeholdersAt(14); len(got) == 0 || got[0] != trLines("placeholder_day")[0] {
		t.Fatalf("day got %v", got)
	}
	for _, set := range [][]string{trLines("placeholder_day"), trLines("placeholder_night"), trLines("placeholder_morning")} {
		for _, text := range set {
			if !strings.Contains(text, "? shortcuts") {
				t.Fatalf("placeholder missing shortcut hint: %q", text)
			}
		}
	}
}

func TestStatusLineFitsNarrowTerminal(t *testing.T) {
	line := statusLine("•", accent.paint("Whale-chan is pretending not to be sleepy…")+dim.paint(" (12s · esc to interrupt)"), 24)
	if len(line) != 1 || textWidth(line[0]) > 24 {
		t.Fatalf("line does not fit: %q width=%d", line, textWidth(line[0]))
	}
}
