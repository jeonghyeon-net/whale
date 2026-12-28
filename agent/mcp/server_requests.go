package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
)

type offer struct {
	tools        []toolDefinition
	instructions string
}

func (s *server) open(ctx context.Context) (offer, error) {
	ctx, cancel := s.limitStart(ctx)
	defer cancel()
	current, err := s.connect(ctx)
	if err != nil {
		return {}, err
	}
	tools, err := current.listTools(ctx)
	if err != nil {
		return {}, err
	}
	s.noteSuccess()
	return {tools: tools, instructions: strings.TrimSpace(current.greeting.Instructions)}, nil
}

func (s *server) call(ctx context.Context, tool toolDefinition, arguments jsontext.Value) (callResult, error) {
	result, err := s.callOnce(ctx, tool, arguments)
	if errors.Is(err, errSessionExpired) {
		return s.callOnce(ctx, tool, arguments)
	}
	return result, err
}

func (s *server) callOnce(ctx context.Context, tool toolDefinition, arguments jsontext.Value) (result callResult, err error) {
	current, err := s.connect(ctx)
	if err != nil {
		return result, err
	}
	result, err = current.ask[callResult](ctx, {
		Method: methodCallTool,
		Params: {Name: tool.Name, Arguments: arguments},
		schema: tool.InputSchema,
	})
	if err == nil {
		s.noteSuccess()
	}
	return result, err
}
