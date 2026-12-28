package interrupt_agent

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Agents Agents
}

type Agents interface {
	Interrupt(agent string) error
}

func (Tool) Name() string               { return "interrupt_agent" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `Ask a subagent to stop its current work. This call returns without waiting for it to stop. You can continue a subagent's conversation later with send_message.`

const parameters = `{
	"type": "object",
	"properties": {
		"agent": {"type": "string", "description": "The name of an agent created under you."}
	},
	"required": ["agent"]
}`
