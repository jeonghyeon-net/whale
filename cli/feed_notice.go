package main

import (
	"cmp"
	"fmt"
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
		f.add(noteEntry, func(shown frame) []string { return {painted.paint(shorten(line, shown.columns))} })
	}
}

func shortNotice(text string) (style, string) {
	if found := agentNotice.FindStringSubmatch(text); found != nil {
		state := cmp.Or(say.agentStates[found[2]], found[2])
		return endStyle(found[2] == "finished" || found[2] == "ended its turn"), fmt.Sprintf(say.noticeAgent, found[1], state)
	}
	if found := jobNotice.FindStringSubmatch(text); found != nil {
		state := cmp.Or(say.jobStates[found[2]], found[2])
		isGood := found[2] == "completed" && strings.HasPrefix(found[3], "exit code: 0")
		return endStyle(isGood), fmt.Sprintf(say.noticeJob, found[1], state, jobDetail(found[3]))
	}
	lines := strings.Split(text, "\n")
	index := slices.IndexFunc(lines, func(line string) bool { return line != "" && !strings.HasPrefix(line, "<") })
	if index < 0 {
		return dim, ""
	}
	return dim, lines[index]
}

func jobDetail(detail string) string {
	code, hasCode := strings.CutPrefix(detail, "exit code: ")
	signal, hasSignal := strings.CutPrefix(detail, "signal: ")
	switch {
	case strings.Contains(detail, "a process it left behind is still running"):
		return say.jobDetailLeftProcess
	case hasCode:
		return fmt.Sprintf(say.jobExit, code)
	case hasSignal:
		return fmt.Sprintf(say.jobDetailSignal, signal)
	case detail == "killed before exit":
		return say.jobDetailKilledBeforeExit
	}
	return detail
}

func endStyle(isGood bool) style {
	if isGood {
		return green
	}
	return red
}
