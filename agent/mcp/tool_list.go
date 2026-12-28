package mcp

import (
	"context"
	"encoding/json/jsontext"
)

type toolPage struct {
	Tools      []toolDefinition `json:"tools"`
	NextCursor *cursor          `json:"nextCursor"`
	cursor     *cursor
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema jsontext.Value `json:"inputSchema"`
	Annotations struct {
		IsReadOnly bool `json:"readOnlyHint"`
	} `json:"annotations"`
}

func (c *connection) listTools(ctx context.Context) ([]toolDefinition, error) {
	if c.greeting.Capabilities.Tools == nil {
		return nil, nil
	}
	page, err := c.toolPage(ctx, nil)
	tools := page.Tools
	for err == nil && page.hasNext() {
		page, err = c.toolPage(ctx, page.NextCursor)
		tools = append(tools, page.Tools...)
	}
	return tools, err
}

func (c *connection) toolPage(ctx context.Context, cursor *cursor) (toolPage, error) {
	page, err := c.ask[toolPage](ctx, {Method: methodListTools, Params: {Cursor: cursor}})
	page.cursor = cursor
	return page, err
}

func (p toolPage) hasNext() bool {
	return p.NextCursor != nil && (p.cursor == nil || *p.cursor != *p.NextCursor)
}
