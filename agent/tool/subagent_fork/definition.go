package subagent_fork

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Subagents Subagents
}

type Subagents interface {
	Fork(context.Context, Task) (name string, err error)
}

type Task struct {
	Description string `json:"description"`
	Name        string `json:"name"`
	Prompt      string `json:"prompt"`
}

func (Tool) Name() string               { return "subagent_fork" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Delegate a task to a subagent that inherits this conversation through the last completed step, including earlier tool results in this turn. Use it for follow-up analysis, review, or other work that needs this context. This tool starts an independently managed subagent and immediately returns its name. If you are still online when it finishes, the runtime automatically delivers its completion notice. The notice includes the final answer. Use `send_message` to steer it while running or continue its conversation after it finishes."

const parameters = `{
	"type": "object",
	"properties": {
		"description": {"type": "string", "description": "A short (3-5 word) description of the delegated task, for display. Use the language of the user's current request."},
		"name": {"type": "string", "description": "Optional short name for the subagent, unique among the subagents you create: lower-case letters, digits, and hyphens, starting with a letter, at most 32 characters; lead is reserved for the root agent. Omitted names default to agent-1, agent-2, and so on."},
		"prompt": {"type": "string", "description": "The task for the subagent. Include any new instructions or context from the current step that it needs."}
	},
	"required": ["description", "prompt"]
}`
