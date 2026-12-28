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
