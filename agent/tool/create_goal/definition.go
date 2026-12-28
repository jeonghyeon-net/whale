package create_goal

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Goals Goals
}

type Goals interface {
	Create(objective string, maxRounds int) (string, error)
}

func (Tool) Name() string               { return "create_goal" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Create a persisted goal that keeps this session working across automatic continuation rounds. Use it when the direct human request is a long-running objective, even if the user did not say "goal"; not for single-turn work.`

const parameters = `{
	"type": "object",
	"properties": {
		"objective": {"type": "string", "description": "The concrete completion objective inferred from the direct human request."},
		"max_goal_rounds": {"type": "integer", "minimum": 1, "description": "Optional limit on automatic continuation rounds."}
	},
	"required": ["objective"]
}`
