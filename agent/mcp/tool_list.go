package mcp

import (
	"context"
	"encoding/json/jsontext"
)

type toolPage struct {
	Tools      []toolDefinition `json:"tools"`
	NextCursor cursor           `json:"nextCursor"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema jsontext.Value `json:"inputSchema"`
	Annotations struct {
		IsReadOnly bool `json:"readOnlyHint"`
	} `json:"annotations"`
	mirrorPlan *headerPlan
}

func (c *connection) listTools(ctx context.Context) ([]toolDefinition, error) {
	if c.greeting.Capabilities.Tools == nil {
		return nil, nil
	}
	page, err := c.toolPage(ctx, nil)
	tools, seen := page.Tools, map[cursor]bool{"": true}
	for err == nil && !seen[page.NextCursor] {
		next := page.NextCursor
		seen[next] = true
		page, err = c.toolPage(ctx, &next)
		tools = append(tools, page.Tools...)
	}
	return tools, err
}

func (c *connection) toolPage(ctx context.Context, from *cursor) (toolPage, error) {
	return c.ask[toolPage](ctx, {Method: methodListTools, Params: {Cursor: from}})
}
