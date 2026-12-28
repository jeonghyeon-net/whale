package subagent_fork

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
	if strings.TrimSpace(task.Prompt) == "" {
		return "", errors.New("invalid arguments: prompt is required")
	}
	name, err := t.Subagents.Fork(ctx, task)
	if err != nil {
		return "", err
	}
	return "started subagent " + name, nil
}
