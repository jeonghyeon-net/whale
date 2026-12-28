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
	var update Update
	if err := json.Unmarshal(data, &update); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if err := update.check(); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	return t.Goals.Update(update)
}

func (u Update) check() error {
	hasEdit := u.Objective != "" || u.MaxRounds != 0
	switch {
	case u.MaxRounds < 0:
		return errors.New("max_goal_rounds must be positive")
	case hasEdit != (u.Action == Edit):
		return errors.New("objective or max_goal_rounds go with action edit, and only with it")
	case u.Action == Blocked && strings.TrimSpace(u.BlockedReason) == "":
		return errors.New("blocked_reason is required with action blocked")
	}
	return nil
}
