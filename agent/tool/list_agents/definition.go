package list_agents

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Agents Agents
}

type Agents interface {
	List() string
}

func (Tool) Name() string               { return "list_agents" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = `List your entire subagent tree: the root agent and all subagents, including yourself. Rows carry names, descriptions, and status. You can message any other agent in the subagent tree. running means it is working; inactive means no turn is executing; it does not indicate task completion, success, or failure. While you remain active, you will be notified when a direct child finishes; there is no need to keep checking its status. Use send_message to continue the conversation.`

const parameters = `{
	"type": "object",
	"properties": {}
}`
