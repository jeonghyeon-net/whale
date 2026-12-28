package interrupt_agent

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
)

type arguments struct {
	Agent string `json:"agent"`
}

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if err := t.Agents.Interrupt(arguments.Agent); err != nil {
		return "", err
	}
	return "interrupt requested for agent " + arguments.Agent, nil
}
