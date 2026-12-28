package send_message

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

type arguments struct {
	Agent   string `json:"agent"`
	Message string `json:"message"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if strings.TrimSpace(arguments.Message) == "" {
		return "", errors.New("message is required")
	}
	if err := t.Agents.Message(ctx, arguments.Agent, arguments.Message); err != nil {
		return "", err
	}
	return "message delivered to agent " + arguments.Agent, nil
}
