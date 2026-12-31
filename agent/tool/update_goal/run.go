package update_goal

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
		Action        Action  `json:"action"`
		Objective     *string `json:"objective"`
		MaxRounds     *int    `json:"max_goal_rounds"`
		BlockedReason *string `json:"blocked_reason"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	update := Update{Action: arguments.Action}
	if arguments.Objective != nil {
		update.Objective, update.objectiveSet = *arguments.Objective, true
	}
	if arguments.MaxRounds != nil {
		update.MaxRounds, update.maxRoundsSet = *arguments.MaxRounds, true
	}
	if arguments.BlockedReason != nil {
		update.BlockedReason = *arguments.BlockedReason
	}
	if err := update.check(); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if update.objectiveSet {
		update.Objective = strings.TrimSpace(update.Objective)
	}
	return t.Goals.Update(update)
}

func (u Update) check() error {
	switch u.Action {
	case Edit, Pause, Resume, Complete, Blocked:
	default:
		return errors.New("action must be one of edit, pause, resume, complete, blocked")
	}
	hasObjective := u.objectiveSet || u.Objective != ""
	hasMaxRounds := u.maxRoundsSet || u.MaxRounds != 0
	if hasObjective && strings.TrimSpace(u.Objective) == "" {
		return errors.New("objective must not be blank")
	}
	if hasMaxRounds && u.MaxRounds <= 0 {
		return errors.New("max_goal_rounds must be positive")
	}
	if (hasObjective || hasMaxRounds) != (u.Action == Edit) {
		return errors.New("objective or max_goal_rounds go with action edit, and only with it")
	}
	if u.Action == Blocked && strings.TrimSpace(u.BlockedReason) == "" {
		return errors.New("blocked_reason is required with action blocked")
	}
	return nil
}
