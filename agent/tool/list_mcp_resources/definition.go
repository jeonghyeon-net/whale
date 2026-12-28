package list_mcp_resources

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Servers Servers
}

type Servers interface {
	ListResources(ctx context.Context, server, cursor string) (string, error)
}

func (Tool) Name() string               { return "list_mcp_resources" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "List resources available from an MCP server."

const parameters = `{
	"type": "object",
	"properties": {
		"server": {"type": "string", "description": "Configured MCP server name."},
		"cursor": {"type": "string", "description": "Continuation cursor returned by this server."}
	},
	"required": ["server"]
}`
