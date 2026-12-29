package main

import (
	"os"
	"strings"
)

type terminalKind string

const (
	kitty         terminalKind = "kitty"
	ghostty       terminalKind = "ghostty"
	wezTerm       terminalKind = "wezterm"
	iTerm         terminalKind = "iterm"
	mintty        terminalKind = "mintty"
	appleTerminal terminalKind = "apple terminal"
	otherTerminal terminalKind = ""
)

func currentTerminal() terminalKind {
	program, term := strings.ToLower(os.Getenv("TERM_PROGRAM")), strings.ToLower(os.Getenv("TERM"))
	switch {
	case os.Getenv("TMUX") != "" || os.Getenv("STY") != "":
		return otherTerminal
	case program == "apple_terminal":
		return appleTerminal
	case program == "ghostty" || strings.Contains(term, "ghostty") || os.Getenv("GHOSTTY_RESOURCES_DIR") != "":
		return ghostty
	case program == "wezterm" || os.Getenv("WEZTERM_EXECUTABLE") != "":
		return wezTerm
	case strings.Contains(term, "kitty") || os.Getenv("KITTY_WINDOW_ID") != "":
		return kitty
	case program == "iterm.app" || strings.Contains(strings.ToLower(os.Getenv("LC_TERMINAL")), "iterm"):
		return iTerm
	case program == "mintty":
		return mintty
	}
	return otherTerminal
}

func supportsTrueColor() bool {
	color, kind := strings.ToLower(os.Getenv("COLORTERM")), currentTerminal()
	return strings.Contains(color, "truecolor") || strings.Contains(color, "24bit") || kind != otherTerminal && kind != appleTerminal
}
