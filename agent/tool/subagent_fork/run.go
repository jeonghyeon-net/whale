package subagent_fork

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

type arguments struct {
	Description string `json:"description"`
	Name        string `json:"name"`
	Prompt      string `json:"prompt"`
}

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments arguments
	if err := cmp.Or(json.Unmarshal(data, &arguments), arguments.validate()); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	name, err := t.Subagents.Start(ctx, arguments.Name, arguments.Description, arguments.Prompt)
	if err != nil {
		return "", err
	}
	return "started subagent " + name, nil
}

func (a *arguments) validate() error {
	if strings.TrimSpace(a.Prompt) == "" {
		return errors.New("prompt is required")
	}
	return nil
}
