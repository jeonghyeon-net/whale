package get_goal

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Goals Goals
}

type Goals interface {
	Describe() (string, error)
}

func (Tool) Name() string               { return "get_goal" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Read the current session goal: its objective, phase and rounds.`

const parameters = `{"type": "object", "properties": {}}`
