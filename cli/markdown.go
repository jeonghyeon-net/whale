package main

import (
	"regexp"
	"strings"
)

type markdown struct {
	isCode bool
}

var (
	heading    = regexp.MustCompile(`^#{1,6} +`)
	bullet     = regexp.MustCompile(`^(\s*)[-*+] +`)
	inlineMark = regexp.MustCompile("`[^`]+`|\\*\\*[^*]+\\*\\*")
)

func (m *markdown) render(line string, columns int) string {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, "```"):
		m.isCode = !m.isCode
		return dim.paint(line)
	case m.isCode:
		return cyan.paint(line)
	case heading.MatchString(line):
		return bold.paint(strings.ReplaceAll(heading.ReplaceAllString(line, ""), "**", ""))
	case strings.HasPrefix(trimmed, ">") || trimmed == "---":
		return dim.paint(line)
	}
	return inlineMark.ReplaceAllStringFunc(wrapWords(bullet.ReplaceAllString(line, "$1• "), columns), renderInline)
}

func renderInline(marked string) string {
	if marked[0] == '`' {
		return cyan.paint(strings.Trim(marked, "`"))
	}
	return bold.paint(strings.Trim(marked, "*"))
}
