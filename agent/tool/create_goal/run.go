package create_goal

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Objective string `json:"objective"`
		MaxRounds int    `json:"max_goal_rounds"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if strings.TrimSpace(arguments.Objective) == "" || arguments.MaxRounds < 0 {
		return "", errors.New("invalid arguments: objective is required and max_goal_rounds must be positive")
	}
	return t.Goals.Create(arguments.Objective, arguments.MaxRounds)
}
