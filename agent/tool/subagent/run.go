package subagent

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

func (t Tool) Run(ctx context.Context, arguments jsontext.Value) (string, error) {
	var task Task
	if err := json.Unmarshal(arguments, &task); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if err := task.validate(); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	name, err := t.Subagents.Start(ctx, task)
	if err != nil {
		return "", err
	}
	return "started subagent " + name, nil
}

func (t Task) validate() error {
	switch {
	case strings.TrimSpace(t.Prompt) == "":
		return errors.New("prompt is required")
	case (t.Provider == "") != (t.Model == ""):
		return errors.New("provider and model must be given together")
	case t.ReasoningEffort != "" && t.Model == "":
		return errors.New("reasoning_effort requires provider and model")
	}
	return nil
}
