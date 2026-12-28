package list_mcp_resource_templates

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Server string `json:"server"`
		Cursor string `json:"cursor"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	return t.Servers.ListResourceTemplates(ctx, arguments.Server, arguments.Cursor)
}
