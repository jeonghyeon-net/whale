package main

import (
	"os"
	"strings"
)

type style string

const (
	plain   style = ""
	bold    style = "\x1b[1m"
	dim     style = "\x1b[2m"
	italic  style = "\x1b[3m"
	struck  style = "\x1b[9m"
	red     style = "\x1b[38;5;174m"
	green   style = "\x1b[38;5;72m"
	yellow  style = "\x1b[38;5;179m"
	accent  style = "\x1b[38;5;68m"
	pink    style = "\x1b[38;5;211m"
	aqua    style = "\x1b[38;5;74m"
	rule    style = "\x1b[38;5;60m"
	added   style = "\x1b[48;5;23m\x1b[97m"
	removed style = "\x1b[48;5;53m\x1b[97m"
	thought style = "\x1b[2m\x1b[3m"
)

var message = messageTint()

func messageTint() style {
	if supportsTrueColor() {
		return "\x1b[48;2;37;43;56m"
	}
	return "\x1b[48;5;235m"
}

func supportsTrueColor() bool {
	if color := strings.ToLower(os.Getenv("COLORTERM")); strings.Contains(color, "truecolor") || strings.Contains(color, "24bit") {
		return true
	}
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if program == "iterm.app" || program == "wezterm" || program == "ghostty" {
		return true
	}
	if strings.Contains(strings.ToLower(os.Getenv("LC_TERMINAL")), "iterm") || os.Getenv("KITTY_WINDOW_ID") != "" {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	return strings.Contains(term, "kitty") || strings.Contains(term, "ghostty")
}

const resetStyle = "\x1b[0m"

var colorEnabled = os.Getenv("WHALE_NO_COLOR") == ""

func (s style) paint(text string) string {
	if s == plain || text == "" || !colorEnabled {
		return text
	}
	return string(s) + strings.ReplaceAll(text, "\n", resetStyle+"\n"+string(s)) + resetStyle
}

func (s style) paintAll(lines []string) []string {
	painted := make([]string, len(lines))
	for index, line := range lines {
		painted[index] = s.paint(line)
	}
	return painted
}
