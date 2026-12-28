package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var matchedLine = regexp.MustCompile(`(?m)^\d+[:-]`)

func (r *toolReport) describeResult(call session.ToolCall, result string, took time.Duration) {
	switch call.Name {
	case "edit", "apply_patch":
		r.painted = dim
		r.summary = []string{r.change.summary()}
	case "write":
		r.describeWritten(call)
	case "read":
		r.summarize(trf("result_read_fmt", countLabel(len(numberedLine.FindAllString(result, -1)), "line")), result)
	case "read_image":
	case "glob":
		r.summarize(trf("result_found_files_fmt", countLabel(foundLines(result), "file")), result)
	case "grep":
		r.summarize(trf("result_found_lines_fmt", countLabel(len(matchedLine.FindAllString(result, -1)), "line")), result)
	case "web_search":
		r.summarize(trf("result_search_fmt", inTime(took)), result)
	case "web_fetch":
		r.summarize(trf("result_fetched_fmt", float64(len(result))/1000, inTime(took)), result)
	case "skill":
		r.painted = dim
		r.summary = []string{tr("result_skill")}
	case "wait_agent":
		r.painted = dim
		r.title, r.summary = "", []string{trf("result_waited_fmt", inTime(took))}
	default:
		r.describeOutput(result)
	}
}

func (r *toolReport) describeOutput(result string) {
	r.painted = plain
	if strings.HasPrefix(result, "started ") {
		r.painted = dim
		r.summary = []string{tr("result_background")}
		return
	}
	if output, code, hasFailed := cutExitCode(result); hasFailed {
		r.mark, r.painted = red, red
		result = strings.TrimSpace(trf("result_error_fmt", trf("exit_code_fmt", code)))
		if output != "" {
			result += "\n" + output
		}
	}
	r.preview(result)
}

var exitCode = regexp.MustCompile(`\n\[exit code: (\d+)\]$`)

func cutExitCode(result string) (output, code string, hasFailed bool) {
	found := exitCode.FindStringSubmatchIndex(result)
	if found == nil {
		return result, "", false
	}
	return result[:found[0]], result[found[2]:found[3]], true
}

var numberedLine = regexp.MustCompile(`(?m)^\d+: `)

func (r *toolReport) summarize(summary, result string) {
	r.painted = dim
	r.summary, r.hidden = []string{summary}, strings.Count(result, "\n")+1
}

const previewedWrittenLines = 10

func (r *toolReport) describeWritten(call session.ToolCall) {
	lines := splitLines(argumentsOf(call)["content"])
	r.painted = plain
	r.summary = []string{dim.paint(trf("result_written_fmt", countLabel(len(lines), "line"), r.title))}
	for index, line := range lines[:min(len(lines), previewedWrittenLines)] {
		r.summary = append(r.summary, dim.paint(fmt.Sprintf("%*d ", len(fmt.Sprint(len(lines))), index+1))+" "+strings.Clone(line))
	}
	r.left = len(lines) - min(len(lines), previewedWrittenLines)
}

func foundLines(result string) int {
	found := 0
	for line := range strings.SplitSeq(result, "\n") {
		found += amount(line != "" && line[0] != '[' && !strings.HasPrefix(line, "No files found"))
	}
	return found
}

func inTime(took time.Duration) string {
	if took < time.Second {
		return ""
	}
	return trf("in_time_fmt", humanDuration(took))
}
