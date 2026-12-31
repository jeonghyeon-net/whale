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
		MaxRounds *int   `json:"max_goal_rounds"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	objective := strings.TrimSpace(arguments.Objective)
	if objective == "" {
		return "", errors.New("invalid arguments: objective is required")
	}
	maxRounds := 0
	if arguments.MaxRounds != nil {
		if *arguments.MaxRounds < 1 {
			return "", errors.New("invalid arguments: max_goal_rounds must be positive")
		}
		maxRounds = *arguments.MaxRounds
	}
	return t.Goals.Create(objective, maxRounds)
}
