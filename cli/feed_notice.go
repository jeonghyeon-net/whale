package main

import (
	"regexp"
	"slices"
	"strings"
)

var (
	agentNotice = regexp.MustCompile(`^Background subagent (\S+) (finished|was stopped|ran out of room|failed|ended its turn)`)
	jobNotice   = regexp.MustCompile(`(?s)^background job \S+ \(bash: (.*?)\) finished \[status: (\w+)(?:, ([^\]]*))?\]`)
)

func (f *feed) showNotice(text string) {
	if strings.HasPrefix(text, "<system-reminder>") {
		return
	}
	painted, line := shortNotice(clean(text))
	if line != "" {
		f.add(noteEntry, func(shown frame) []string { return []string{painted.paint("● ") + shorten(line, shown.columns-2)} })
	}
}

func shortNotice(text string) (style, string) {
	if found := agentNotice.FindStringSubmatch(text); found != nil {
		return endStyle(found[2] == "finished" || found[2] == "ended its turn"), "Agent " + found[1] + " " + found[2]
	}
	if found := jobNotice.FindStringSubmatch(text); found != nil {
		isGood := found[2] == "completed" && strings.HasPrefix(found[3], "exit code: 0")
		return endStyle(isGood), `Background command "` + found[1] + `" ` + found[2] + " (" + found[3] + ")"
	}
	lines := strings.Split(text, "\n")
	index := slices.IndexFunc(lines, func(line string) bool { return line != "" && !strings.HasPrefix(line, "<") })
	if index < 0 {
		return dim, ""
	}
	return dim, lines[index]
}

func endStyle(isGood bool) style {
	if isGood {
		return green
	}
	return red
}
