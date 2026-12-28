package main

import "strings"

type style string

const (
	plain   style = ""
	bold    style = "\x1b[1m"
	dim     style = "\x1b[2m"
	italic  style = "\x1b[3m"
	struck  style = "\x1b[9m"
	red     style = "\x1b[31m"
	green   style = "\x1b[32m"
	yellow  style = "\x1b[33m"
	accent  style = "\x1b[38;5;111m"
	message style = "\x1b[48;5;237m\x1b[97m"
	added   style = "\x1b[48;5;22m\x1b[97m"
	removed style = "\x1b[48;5;52m\x1b[97m"
	thought style = "\x1b[2m\x1b[3m"
)

const resetStyle = "\x1b[0m"

func (s style) paint(text string) string {
	if s == plain || text == "" {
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
