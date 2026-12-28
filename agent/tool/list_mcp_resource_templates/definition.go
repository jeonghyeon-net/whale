package list_mcp_resource_templates

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Servers Servers
}

type Servers interface {
	ListResourceTemplates(ctx context.Context, server, cursor string) (string, error)
}

func (Tool) Name() string               { return "list_mcp_resource_templates" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "List parameterized resource URI templates from an MCP server."

const parameters = `{
	"type": "object",
	"properties": {
		"server": {"type": "string", "description": "Configured MCP server name."},
		"cursor": {"type": "string", "description": "Continuation cursor returned by this server."}
	},
	"required": ["server"]
}`
