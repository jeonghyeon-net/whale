package main

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTurnNotificationMessages(t *testing.T) {
	if got := turnNotificationMessage(1500*time.Millisecond, nil); !strings.HasPrefix(got, "Finished in 2s") || strings.Contains(got, "Whale-chan") {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(time.Second, nil); !strings.HasPrefix(got, "Finished in 1s") {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(0, nil); !strings.HasPrefix(got, "Finished") {
		t.Fatalf("got %q", got)
	}
	if got := turnNotificationMessage(2*time.Second, errors.New("network\tfailed")); !strings.Contains(got, "Needs help: network failed") {
		t.Fatalf("got %q", got)
	}
}

func TestTerminalNotificationSequences(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("WEZTERM_EXECUTABLE", "")
	t.Setenv("GHOSTTY_RESOURCES_DIR", "")
	t.Setenv("KITTY_WINDOW_ID", "")
	if got := terminalNotificationSequence("Finished in 2s"); !strings.HasPrefix(got, "\x1b]9;") || !strings.HasSuffix(got, "\x07") {
		t.Fatalf("iterm sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "WezTerm")
	if got := terminalNotificationSequence("done\x07\x1b"); !strings.HasPrefix(got, "\x1b]777;notify;Whale-chan;done") || strings.Count(got, "\x07") != 1 {
		t.Fatalf("wezterm sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "ghostty")
	if got := terminalNotificationSequence("Finished"); !strings.HasPrefix(got, "\x1b]777;notify;Whale-chan;Finished") {
		t.Fatalf("ghostty sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	if got := terminalNotificationSequence("done"); got != "" {
		t.Fatalf("apple terminal sequence %q", got)
	}
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("KITTY_WINDOW_ID", "1")
	if got := terminalNotificationSequence("Finished"); !strings.Contains(got, "\x1b]99;i=whale:d=0;Whale-chan\x1b\\") || !strings.Contains(got, "d=1:p=body;Finished\x1b\\") {
		t.Fatalf("kitty sequence %q", got)
	}
	if runtime.GOOS == "darwin" {
		if _, _, ok := desktopNotificationCommand("done"); !ok {
			t.Fatal("expected osascript notification command on Apple Terminal")
		}
	}
}
