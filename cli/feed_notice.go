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
		f.add(noteEntry, func(shown frame) []string { return []string{painted.paint(shorten(line, shown.columns))} })
	}
}

func shortNotice(text string) (style, string) {
	if found := agentNotice.FindStringSubmatch(text); found != nil {
		statusKey := "notice_agent_" + strings.ReplaceAll(found[2], " ", "_")
		status := tr(statusKey)
		if status == statusKey {
			status = found[2]
		}
		return endStyle(found[2] == "finished" || found[2] == "ended its turn"), trf("notice_agent_fmt", found[1], status)
	}
	if found := jobNotice.FindStringSubmatch(text); found != nil {
		isGood := found[2] == "completed" && strings.HasPrefix(found[3], "exit code: 0")
		statusKey := "job_status_" + found[2]
		status := tr(statusKey)
		if status == statusKey {
			status = found[2]
		}
		extra := found[3]
		if code, ok := strings.CutPrefix(extra, "exit code: "); ok {
			extra = trf("job_exit_fmt", code)
		}
		return endStyle(isGood), trf("notice_job_fmt", found[1], status, extra)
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
