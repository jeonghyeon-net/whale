package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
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

var toolTitles = map[session.ToolName]string{
	"edit": "Update", "apply_patch": "Update", "glob": "Search", "grep": "Search", "web_fetch": "Fetch",
	"subagent": "Agent", "subagent_fork": "Agent", "todo_write": "Update Todos", "job_output": "Read Job", "job_kill": "Stop Job",
}

func toolTitle(name session.ToolName) string {
	if title := toolTitles[name]; title != "" {
		return title
	}
	if server, tool, isExternal := strings.Cut(strings.TrimPrefix(string(name), "mcp__"), "__"); isExternal {
		return server + " - " + tool
	}
	words := strings.Split(string(name), "_")
	for index, word := range words {
		words[index] = strings.ToUpper(word[:min(1, len(word))]) + word[min(1, len(word)):]
	}
	return strings.Join(words, " ")
}
