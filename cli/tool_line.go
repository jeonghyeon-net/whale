package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var tellingArguments = []string{"command", "file_path", "url", "description", "name", "agent", "skill", "objective", "action", "job_id", "uri"}

func argumentsOf(call session.ToolCall) map[string]string {
	var encoded map[string]jsontext.Value
	json.Unmarshal([]byte(call.Arguments), &encoded)
	arguments := map[string]string{}
	for name, value := range encoded {
		arguments[name] = textOf(value)
	}
	return arguments
}

func describeCall(call session.ToolCall) string {
	arguments := argumentsOf(call)
	switch call.Name {
	case "apply_patch":
		return patchedFiles(arguments["input"])
	case "glob", "grep":
		return named(arguments, "pattern", "path", "include")
	case "web_search":
		return `"` + arguments["queries"] + `"`
	case "sessions":
		return named(arguments, "action", "id", "query")
	case "read":
		return arguments["file_path"] + shownRange(arguments["offset"], arguments["limit"])
	}
	index := slices.IndexFunc(tellingArguments, func(name string) bool { return arguments[name] != "" })
	if index < 0 || strings.HasPrefix(string(call.Name), "mcp__") {
		return named(arguments, slices.Sorted(maps.Keys(arguments))...)
	}
	return arguments[tellingArguments[index]]
}

func named(arguments map[string]string, names ...string) string {
	var parts []string
	for _, name := range slices.DeleteFunc(names, func(name string) bool { return arguments[name] == "" }) {
		parts = append(parts, fmt.Sprintf(`%s: "%s"`, name, arguments[name]))
	}
	return strings.Join(parts, ", ")
}

func shownRange(offset, limit string) string {
	first, _ := strconv.Atoi(offset)
	count, _ := strconv.Atoi(limit)
	switch {
	case count > 0:
		return trf("range_lines_fmt", max(first, 1), max(first, 1)+count-1)
	case first > 1:
		return trf("range_from_fmt", first)
	}
	return ""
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
	var text string
	var texts []string
	switch {
	case json.Unmarshal(value, &text) == nil:
		return clean(text)
	case json.Unmarshal(value, &texts) == nil:
		return clean(strings.Join(texts, ", "))
	}
	return clean(string(value))
}

var toolTitles = map[session.ToolName]string{
	"edit": "Update", "apply_patch": "Update", "glob": "Search", "grep": "Search", "web_fetch": "Fetch",
	"subagent": "Agent", "subagent_fork": "Agent", "todo_write": "Update Todos", "job_output": "Read Job", "job_kill": "Stop Job",
}

func toolTitle(name session.ToolName) string {
	if title := tr("tool_" + string(name)); title != "tool_"+string(name) {
		return title
	}
	if title := toolTitles[name]; title != "" {
		return title
	}
	if server, tool, isExternal := strings.Cut(strings.TrimPrefix(string(name), "mcp__"), "__"); isExternal {
		return server + " - " + tool + " (MCP)"
	}
	words := strings.Split(string(name), "_")
	for index, word := range words {
		words[index] = strings.ToUpper(word[:min(1, len(word))]) + word[min(1, len(word)):]
	}
	return strings.Join(words, " ")
}
