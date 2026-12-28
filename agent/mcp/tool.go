package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
)

type Tool struct {
	name       string
	server     *server
	definition toolDefinition
}

var emptySchema = jsontext.Value(`{"type":"object"}`)

func newTool(server *server, definition toolDefinition) *Tool {
	if definition.InputSchema.Kind() != '{' {
		definition.InputSchema = emptySchema
	}
	return &Tool{name: publicToolName(server.name, definition.Name), server: server, definition: definition}
}

func (t *Tool) Name() string               { return t.name }
func (t *Tool) Description() string        { return t.definition.Description }
func (t *Tool) Parameters() jsontext.Value { return t.definition.InputSchema }
func (t *Tool) Parallel() bool             { return t.definition.Annotations.IsReadOnly }

var errArguments = errors.New("invalid arguments: a JSON object is needed")

func (t *Tool) Run(ctx context.Context, arguments jsontext.Value) (string, error) {
	if !arguments.IsValid(acceptSloppyJSON) || arguments.Kind() != '{' {
		return "", errArguments
	}
	text, err := t.run(ctx, arguments)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	maxBytes := t.server.place.maxOutputBytes
	if err != nil {
		return "", errors.New(limitText(err.Error(), maxBytes))
	}
	return limitText(text, maxBytes), nil
}

func (t *Tool) run(ctx context.Context, arguments jsontext.Value) (string, error) {
	result, err := t.server.call(ctx, t.definition, arguments)
	if err != nil {
		return "", fmt.Errorf("MCP tool %q failed: %w", t.definition.Name, err)
	}
	return result.read(t.definition.Name)
}
