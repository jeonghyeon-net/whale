package main

import (
	"regexp"
	"strings"
)

type markdown struct {
	fence  string
	table  []string
	blanks int
}

type paragraph struct {
	first, rest string
	text        string
	isCode      bool
}

var (
	heading    = regexp.MustCompile(`^#{1,6} +`)
	listItem   = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)]) +`)
	codeFence  = regexp.MustCompile("^(`{3,}|~{3,})([^`]*)$")
	inlineMark = regexp.MustCompile(strings.Join([]string{
		"```.+?```", "``.+?``", "`[^`]+`",
		"\\\\[*`~\\[\\]]",
		`[\w)\]/.]\*+[\w(]`,
		`\*\*\S(?:.*?\S)??\*\*`,
		`~~[^~]+~~`,
		`\[[^\]]+\]\([^)\s]+\)`,
		`\*[\p{L}\p{N}"'(“‘][^*]*[^*\s/,(]\*`,
	}, "|"))
)

func (m *markdown) isCode() bool { return m.fence != "" }

func (m *markdown) passFence(line string) (isFence bool) {
	found := codeFence.FindStringSubmatch(line)
	switch {
	case found == nil:
		return false
	case !m.isCode():
		m.fence = found[1]
		return true
	case found[2] == "" && strings.HasPrefix(found[1], m.fence):
		m.fence = ""
		return true
	}
	return false
}

func (m *markdown) read(line string) paragraph {
	trimmed := strings.TrimSpace(line)
	switch {
	case m.isCode():
		return {first: "  ", rest: "  ", text: line, isCode: true}
	case heading.MatchString(line):
		return {text: bold.around(paintInline(heading.ReplaceAllString(line, "")))}
	case trimmed == "---" || trimmed == "***":
		return {text: dim.paint("───")}
	case strings.HasPrefix(trimmed, ">"):
		return {first: dim.paint("▎ "), rest: dim.paint("▎ "), text: dim.around(paintInline(strings.TrimSpace(trimmed[1:])))}
	}
	return readListItem(line)
}

func readListItem(line string) paragraph {
	mark := listItem.FindStringSubmatch(line)
	if mark == nil {
		return {text: paintInline(line)}
	}
	sign := mark[2]
	if strings.ContainsAny(sign, "-*+") {
		sign = "-"
	}
	first := mark[1] + sign + " "
	return {first: first, rest: strings.Repeat(" ", textWidth(first)), text: paintInline(line[len(mark[0]):])}
}

func (p paragraph) lines(columns int) []string {
	wrapping := wrapWords
	if p.isCode {
		wrapping = wrap
	}
	return hang(wrapping(p.text, columns-textWidth(p.first)), p.first, p.rest)
}

func paintInline(text string) string { return inlineMark.ReplaceAllStringFunc(text, paintMarked) }

func paintMarked(marked string) string {
	switch {
	case marked[0] == '`':
		return accent.paint(inlineCode(marked))
	case marked[0] == '\\':
		return marked[1:]
	case strings.HasPrefix(marked, "**"):
		return bold.around(paintInline(marked[2 : len(marked)-2]))
	case marked[0] == '~':
		return struck.paint(marked[2 : len(marked)-2])
	case marked[0] == '[':
		label, address, _ := strings.Cut(marked[1:len(marked)-1], "](")
		return label + dim.paint(" ("+address+")")
	case marked[0] == '*':
		return italic.paint(marked[1 : len(marked)-1])
	}
	return marked
}

func inlineCode(marked string) string {
	code := strings.Trim(marked, "`")
	if strings.Contains(code, "`") {
		return strings.TrimSpace(code)
	}
	return code
}
