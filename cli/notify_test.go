package main

import (
	"errors"
	"testing"
	"time"
)

func TestNoticesFitTheTerminal(t *testing.T) {
	for terminal, wanted := range map[terminalKind]string{
		iTerm:         "\x1b]9;done\x07",
		otherTerminal: "\x1b]9;done\x07",
		ghostty:       "\x1b]777;notify;Whale-chan;done\x07",
		kitty:         "\x1b]99;i=whale:d=0;Whale-chan\x1b\\\x1b]99;i=whale:d=1:p=body;done\x1b\\",
		appleTerminal: "",
	} {
		want(t, noticeSequence(terminal, "done"), wanted)
	}
	want(t, endNotice(time.Second, errors.New("network\tfailed")), "Needs help: network failed")
	want(t, titleSequence("bad\x07\x1b]title"), "\x1b]2;bad ]title\x07")
}

func TestTerminalsAreRecognized(t *testing.T) {
	for _, name := range []string{"TERM", "TERM_PROGRAM", "LC_TERMINAL", "KITTY_WINDOW_ID", "GHOSTTY_RESOURCES_DIR", "WEZTERM_EXECUTABLE"} {
		t.Setenv(name, "")
	}
	want(t, currentTerminal(), otherTerminal)
	t.Setenv("TERM", "xterm-kitty")
	want(t, currentTerminal(), kitty)
	for program, wanted := range map[string]terminalKind{"iTerm.app": iTerm, "WezTerm": wezTerm, "ghostty": ghostty, "Apple_Terminal": appleTerminal} {
		t.Setenv("TERM", "xterm-256color")
		t.Setenv("TERM_PROGRAM", program)
		want(t, currentTerminal(), wanted)
	}
}
