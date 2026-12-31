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
	hasResources bool
}

func (s *server) open(ctx context.Context) (offer, error) {
	ctx, cancel := s.limitStart(ctx)
	defer cancel()
	current, err := s.connect(ctx)
	if err != nil {
		s.stop(errClosed)
		return {}, err
	}
	tools, err := current.listTools(ctx)
	if err != nil {
		s.stop(errClosed)
		return {}, err
	}
	s.noteSuccess()
	return {tools: tools, instructions: strings.TrimSpace(current.greeting.Instructions), hasResources: current.greeting.Capabilities.Resources != nil}, nil
}

func (s *server) call(ctx context.Context, tool toolDefinition, arguments jsontext.Value) (callResult, error) {
	return s.ask[callResult](ctx, {
		Method:     methodCallTool,
		Params:     {Name: tool.Name, Arguments: arguments},
		schema:     tool.InputSchema,
		mirrorPlan: tool.mirrorPlan,
	})
}

func (s *server) ask[R answerResult](ctx context.Context, question request) (R, error) {
	result, err := s.askOnce[R](ctx, question)
	if errors.Is(err, errSessionExpired) {
		return s.askOnce[R](ctx, question)
	}
	return result, err
}

func (s *server) askOnce[R answerResult](ctx context.Context, question request) (result R, err error) {
	current, err := s.connect(ctx)
	if err != nil {
		return result, err
	}
	result, err = current.ask[R](ctx, question)
	if err == nil {
		s.noteSuccess()
	}
	return result, err
}
