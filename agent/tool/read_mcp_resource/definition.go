package read_mcp_resource

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Servers Servers
}

type Servers interface {
	ReadResource(ctx context.Context, server, uri string) (string, error)
}

func (Tool) Name() string               { return "read_mcp_resource" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Read an MCP resource by URI from the named server. Use a listed URI or an expanded resource template."

const parameters = `{
	"type": "object",
	"properties": {
		"server": {"type": "string", "description": "Configured MCP server name."},
		"uri": {"type": "string", "description": "Resource URI to read."}
	},
	"required": ["server", "uri"]
}`
