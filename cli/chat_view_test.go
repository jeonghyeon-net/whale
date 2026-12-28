package main

import (
	"strings"
	"testing"
)

func TestStartupShowsCharacterCardInsteadOfInput(t *testing.T) {
	shown := &chat{feed: newFeed("."), busy: startingUp}
	got := visible(shown.view(80, 24).lines)
	if strings.Contains(got, "❯") || strings.Contains(got, "Tell Whale-chan") {
		t.Fatalf("input was shown during startup:\n%s", got)
	}
	if !strings.Contains(got, "╭─ whale") || !strings.Contains(got, "Whale-chan ") || !strings.Contains(got, "…") {
		t.Fatalf("missing startup card:\n%s", got)
	}
}

func TestTerminalTitleShowsSessionTitle(t *testing.T) {
	if got := terminalWindowTitle("파이썬 피보나치 수열 구현"); got != "파이썬 피보나치 수열 구현 — Whale-chan" {
		t.Fatalf("got %q", got)
	}
	if got := terminalWindowTitle(""); got != "Whale-chan" {
		t.Fatalf("empty got %q", got)
	}
	sequence := terminalTitleSequence("bad\x07\x1b]title")
	if !strings.HasPrefix(sequence, "\x1b]2;") || !strings.HasSuffix(sequence, "\x07") ||
		strings.Count(sequence, "\x1b]") != 1 || strings.Count(sequence, "\x07") != 1 {
		t.Fatalf("unsafe sequence %q", sequence)
	}
}
