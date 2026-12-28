package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var tellingArguments = []string{"command", "file_path", "path", "pattern", "query", "queries", "url", "description", "name", "agent", "skill", "objective", "action", "job_id", "uri"}

func describeCall(call session.ToolCall) string {
	var arguments map[string]jsontext.Value
	json.Unmarshal([]byte(call.Arguments), &arguments)
	if call.Name == "apply_patch" {
		return patchedFiles(textOf(arguments["input"]))
	}
	isGiven := func(name string) bool { return textOf(arguments[name]) != "" }
	if index := slices.IndexFunc(tellingArguments, isGiven); index >= 0 {
		return textOf(arguments[tellingArguments[index]])
	}
	if len(arguments) == 0 {
		return ""
	}
	return clean(string(call.Arguments))
}

var fileHeader = regexp.MustCompile(`(?m)^\*\*\* \w+ File: (.+)$`)

func patchedFiles(patch string) string {
	var files []string
	for _, header := range fileHeader.FindAllStringSubmatch(patch, -1) {
		files = append(files, header[1])
	}
	return strings.Join(files, ", ")
}

func textOf(value jsontext.Value) string {
	var texts []string
	if value.Kind() == '"' {
		texts = make([]string, 1)
		json.Unmarshal(value, &texts[0])
	} else {
		json.Unmarshal(value, &texts)
	}
	return clean(strings.Join(texts, ", "))
}

func changedLines(call session.ToolCall) string {
	var arguments struct {
		Old     string `json:"old_string"`
		New     string `json:"new_string"`
		Input   string `json:"input"`
		Content string `json:"content"`
	}
	json.Unmarshal([]byte(call.Arguments), &arguments)
	switch call.Name {
	case "edit":
		return diffLines("-", arguments.Old) + diffLines("+", arguments.New)
	case "apply_patch":
		return paintPatch(clean(arguments.Input))
	case "write":
		return dim.paint("  "+countLines(arguments.Content)) + "\n"
	}
	return ""
}

func diffLines(mark, text string) string {
	if text == "" {
		return ""
	}
	return paintPatch(mark + strings.ReplaceAll(strings.TrimSuffix(clean(text), "\n"), "\n", "\n"+mark))
}

func paintPatch(patch string) string {
	var painted []string
	for line := range strings.SplitSeq(patch, "\n") {
		painted = append(painted, "  "+patchStyle(line).paint(line)+"\n")
	}
	return strings.Join(painted, "")
}

func patchStyle(line string) style {
	switch {
	case strings.HasPrefix(line, "+"):
		return green
	case strings.HasPrefix(line, "-"):
		return red
	}
	return dim
}

func countLines(text string) string {
	count := len(strings.Split(strings.TrimSpace(text), "\n"))
	if count == 1 {
		return "1 line"
	}
	return fmt.Sprintf("%d lines", count)
}

const previewLines = 5

func previewResult(call session.ToolCall, result string) string {
	lines := strings.Split(strings.TrimSpace(clean(result)), "\n")
	switch call.Name {
	case "edit", "apply_patch", "write", "create_goal", "get_goal", "update_goal":
		return ""
	case "read", "glob", "grep", "skill", "web_fetch", "web_search":
		return countLines(result)
	}
	if hidden := len(lines) - previewLines; hidden > 0 {
		lines = append([]string{fmt.Sprintf("… %d more lines", hidden)}, lines[hidden:]...)
	}
	for index := range lines {
		lines[index] = cut(lines[index], columnsOfText()-2)
	}
	return strings.Join(lines, "\n")
}
