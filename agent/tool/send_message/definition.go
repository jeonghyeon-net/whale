package send_message

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Agents Agents
}

type Agents interface {
	Message(ctx context.Context, agent, text string) error
}

func (Tool) Name() string               { return "send_message" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return false }

const description = `Send a message to an agent. A working agent receives it at its next step; an idle agent starts a new turn with it. Returns delivery confirmation.`

const parameters = `{
	"type": "object",
	"properties": {
		"agent": {"type": "string", "description": "The name of another agent in your subagent tree, as shown by list_agents."},
		"message": {"type": "string", "description": "The message to deliver to the agent."}
	},
	"required": ["agent", "message"]
}`
