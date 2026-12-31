package update_goal

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Goals Goals
}

type Goals interface {
	Update(Update) (string, error)
}

type Action string

const (
	Edit     Action = "edit"
	Pause    Action = "pause"
	Resume   Action = "resume"
	Complete Action = "complete"
	Blocked  Action = "blocked"
)

type Update struct {
	Action        Action `json:"action"`
	Objective     string `json:"objective"`
	MaxRounds     int    `json:"max_goal_rounds"`
	BlockedReason string `json:"blocked_reason"`
	objectiveSet  bool
	maxRoundsSet  bool
}

func (Tool) Name() string               { return "update_goal" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Update the current goal.`

const parameters = `{
	"type": "object",
	"properties": {
		"action": {"type": "string", "enum": ["edit", "pause", "resume", "complete", "blocked"], "description": "edit, pause, and resume require a direct human request. complete and blocked are also allowed during an automatic continuation of this goal."},
		"objective": {"type": "string", "description": "Replacement objective; valid only with action edit."},
		"max_goal_rounds": {"type": "integer", "minimum": 1, "description": "Replacement cap; valid only with action edit."},
		"blocked_reason": {"type": "string", "description": "Required only with action blocked: the concrete condition that persisted across rounds and blocks progress."}
	},
	"required": ["action"]
}`
