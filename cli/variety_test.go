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
	if got := runningToolText(0); got != runningPhrases[0] {
		t.Fatalf("got %q", got)
	}
	if got := runningToolText(2600 * time.Millisecond); got != runningPhrases[1] {
		t.Fatalf("got %q", got)
	}
	if got := runningToolText(-time.Second); got != runningPhrases[0] {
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
