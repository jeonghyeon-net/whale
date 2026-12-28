package main

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTurnNotificationMessages(t *testing.T) {
	if got := turnNotificationMessage(1500*time.Millisecond, nil); got != "Whale-chan finished in 2s" {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(time.Second, nil); got != "Whale-chan finished in 1s" {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(0, nil); got != "Whale-chan finished" {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(2*time.Second, errors.New("network\tfailed")); !strings.Contains(got, "Whale-chan needs help: network failed") {
		t.Fatalf("got %q", got)
	}
}

func TestTerminalNotificationSequences(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	t.Setenv("WEZTERM_EXECUTABLE", "")
	t.Setenv("GHOSTTY_RESOURCES_DIR", "")
	if got := terminalNotificationSequence("Whale-chan finished in 2s"); !strings.HasPrefix(got, "\x1b]9;") || !strings.HasSuffix(got, "\x07") {
		t.Fatalf("iterm sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "WezTerm")
	if got := terminalNotificationSequence("done\x07\x1b"); !strings.HasPrefix(got, "\x1b]777;notify;Whale-chan;done") || strings.Count(got, "\x07") != 1 {
		t.Fatalf("wezterm sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	if got := terminalNotificationSequence("done"); got != "" {
		t.Fatalf("apple terminal sequence %q", got)
	}
	if runtime.GOOS == "darwin" {
		if _, _, ok := desktopNotificationCommand("done"); !ok {
			t.Fatal("expected osascript notification command on Apple Terminal")
		}
	}
}
