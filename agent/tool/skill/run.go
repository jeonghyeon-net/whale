package skill

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.Name == "" {
		return "", errors.New("name is required")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return t.Skills.LoadForModel(arguments.Name)
}
