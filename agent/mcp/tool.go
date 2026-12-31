package mcp

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"iter"
)

type Tool struct {
	name           string
	server         *server
	definition     toolDefinition
	maxOutputBytes int
}

var emptySchema = jsontext.Value(`{"type":"object","properties":{}}`)

func withProperties(schema jsontext.Value) jsontext.Value {
	var fields map[string]jsontext.Value
	if json.Unmarshal(schema, &fields, acceptSloppyJSON) != nil || fields == nil {
		return emptySchema
	}
	if fields["properties"].Kind() == '{' && fields["type"] != nil {
		return schema
	}
	if fields["properties"].Kind() != '{' {
		fields["properties"] = jsontext.Value(`{}`)
	}
	fields["type"] = jsontext.Value(`"object"`)
	completed, _ := json.Marshal(fields, json.Deterministic(true), acceptSloppyJSON)
	return completed
}

func newTool(server *server, definition toolDefinition) *Tool {
	definition.InputSchema = withProperties(definition.InputSchema)
	definition.mirrorPlan = newHeaderPlan(definition.InputSchema)
	return &Tool{name: publicToolName(server.name, definition.Name), server: server, definition: definition, maxOutputBytes: server.place.maxOutputBytes}
}

func (t *Tool) Name() string               { return t.name }
func (t *Tool) Description() string        { return t.definition.Description }
func (t *Tool) Parameters() jsontext.Value { return t.definition.InputSchema }
func (t *Tool) Parallel() bool             { return t.definition.Annotations.IsReadOnly }

var errArguments = errors.New("invalid arguments: a JSON object is needed")

func (t *Tool) Run(ctx context.Context, arguments jsontext.Value) (string, error) {
	text, _, err := t.RunWithFiles(ctx, arguments)
	return text, err
}

func (t *Tool) RunWithFiles(ctx context.Context, arguments jsontext.Value) (text string, files iter.Seq2[string, []byte], err error) {
	if !arguments.IsValid(acceptSloppyJSON) || arguments.Kind() != '{' {
		return "", nil, errArguments
	}
	result, err := t.run(ctx, arguments)
	if ctx.Err() != nil {
		return "", nil, ctx.Err()
	}
	if err != nil {
		return "", nil, errors.New(limitText(err.Error(), t.maxOutputBytes))
	}
	return limitText(result.text(t.definition.Name), t.maxOutputBytes), result.images(), nil
}

func (t *Tool) run(ctx context.Context, arguments jsontext.Value) (callResult, error) {
	result, err := t.server.call(ctx, t.definition, arguments)
	if err != nil {
		return result, fmt.Errorf("MCP tool %q failed: %w", t.definition.Name, err)
	}
	result.prepareImages()
	return result, result.problem(t.definition.Name)
}
