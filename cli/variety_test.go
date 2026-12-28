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

func TestPlaceholderRotatesNaturalChoices(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("ko", "Asia/Seoul"); err != nil {
		t.Fatal(err)
	}
	c := &chat{feed: newFeed("."), seed: 42}
	for _, hour := range []int{9, 14, 23} {
		choices := placeholdersAt(hour)
		if len(choices) < 4 {
			t.Fatalf("hour %d too few placeholders: %v", hour, choices)
		}
		for _, text := range choices {
			if text == "" || strings.Contains(text, "딥식쟝") || strings.Contains(text, "단축키") || strings.Contains(text, "야식") || strings.Contains(text, "안 잤") {
				t.Fatalf("unexpected placeholder %q", text)
			}
		}
	}
	if !slices.Contains(placeholdersAt(23), "아직 안 자고 계세요?") {
		t.Fatalf("night placeholders = %v", placeholdersAt(23))
	}
	now := time.Unix(1_800_000_000, 0)
	choices := placeholdersAt(12)
	first := placeholderIndex(now, c.seed, len(choices))
	second := placeholderIndex(now.Add(15*time.Second), c.seed, len(choices))
	if first == second {
		t.Fatal("placeholder did not rotate after 15 seconds")
	}
	c.feed.waiting = []string{"queued"}
	if got := c.placeholder(); !strings.Contains(got, "ctrl+enter") || strings.Contains(got, "단축키") {
		t.Fatalf("queued placeholder got %q", got)
	}
}
func TestPlaceholderIsLocalizedWithoutShortcutSuffix(t *testing.T) {
	preserveLocale(t)
	if err := configureLocale("en", "UTC"); err != nil {
		t.Fatal(err)
	}
	c := &chat{feed: newFeed(".")}
	if got := c.placeholder(); got == "" || strings.Contains(got, "Whale-chan") || strings.Contains(got, "shortcuts") {
		t.Fatalf("got %q", got)
	}
}
func TestStatusLineFitsNarrowTerminal(t *testing.T) {
	line := statusLine("•", accent.paint("Whale-chan is pretending not to be sleepy…")+dim.paint(" (12s · esc to interrupt)"), 24)
	if len(line) != 1 || textWidth(line[0]) > 24 {
		t.Fatalf("line does not fit: %q width=%d", line, textWidth(line[0]))
	}
}
