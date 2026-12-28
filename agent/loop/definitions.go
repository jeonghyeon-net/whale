package loop

import "github.com/jeonghyeon-net/whale/agent/session"

func Definitions(tools []Tool) []session.ToolDefinition {
	var definitions []session.ToolDefinition
	for _, tool := range tools {
		name := session.ToolName(tool.Name())
		definitions = append(definitions, {Name: name, Description: tool.Description(), Parameters: tool.Parameters()})
	}
	return definitions
}
