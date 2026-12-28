package main

import "strings"

type style string

const (
	plain  style = ""
	bold   style = "\x1b[1m"
	dim    style = "\x1b[2m"
	red    style = "\x1b[31m"
	green  style = "\x1b[32m"
	yellow style = "\x1b[33m"
	cyan   style = "\x1b[36m"
)

const resetStyle = "\x1b[0m"

func (s style) paint(text string) string {
	if s == plain || text == "" {
		return text
	}
	return string(s) + strings.ReplaceAll(text, "\n", resetStyle+"\n"+string(s)) + resetStyle
}

func (s style) paintAll(lines []string) []string {
	var painted []string
	for _, line := range lines {
		painted = append(painted, s.paint(line))
	}
	return painted
}
