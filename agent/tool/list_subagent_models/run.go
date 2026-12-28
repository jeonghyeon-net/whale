package list_subagent_models

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.Model != "" && arguments.Provider == "" {
		return "", errors.New("invalid arguments: model requires provider")
	}
	return t.Models.Describe(ctx, arguments.Provider, arguments.Model)
}
