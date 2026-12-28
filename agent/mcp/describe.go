package mcp

import (
	"fmt"
	"slices"
	"strings"
)

func (s *Servers) Describe() string {
	var lines []string
	for _, server := range s.servers {
		others := slices.DeleteFunc(slices.Clone(s.tools), func(tool *Tool) bool { return tool.server == server })
		lines = append(lines, fmt.Sprintf("%s: %d tools", server.name, len(s.tools)-len(others)))
	}
	for _, problem := range s.problems {
		lines = append(lines, problem.Error())
	}
	if len(lines) == 0 {
		return "no MCP servers; add them to ~/.whale/mcp.json or .mcp.json"
	}
	return strings.Join(lines, "\n")
}
