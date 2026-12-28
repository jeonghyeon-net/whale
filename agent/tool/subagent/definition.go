package subagent

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Subagents Subagents
}

type Subagents interface {
	Start(context.Context, Task) (name string, err error)
}

type Task struct {
	Description     string `json:"description"`
	Name            string `json:"name"`
	Prompt          string `json:"prompt"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	ReasoningEffort string `json:"reasoning_effort"`
}

func (Tool) Name() string               { return "subagent" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Delegate a self-contained task to a subagent (a separate agent that works in its own context) to offload focused, independent work — research, a scoped implementation, an analysis — so it does not consume this conversation's context. The subagent returns its result, not its intermediate steps. This tool starts an independently managed subagent and immediately returns its name. If you are still online when it finishes, the runtime automatically delivers its completion notice. The notice includes the final answer. Use `send_message` to steer it while running or continue its conversation after it finishes."

const parameters = `{
	"type": "object",
	"properties": {
		"description": {"type": "string", "description": "A short (3-5 word) description of the delegated task, for display. Use the language of the user's current request."},
		"name": {"type": "string", "description": "Optional short name for the subagent, unique among the subagents you create: lower-case letters, digits, and hyphens, starting with a letter, at most 32 characters; lead is reserved for the root agent. Omitted names default to agent-1, agent-2, and so on."},
		"prompt": {"type": "string", "description": "The complete, self-contained task for the subagent. It does not share this conversation's context, so include everything it needs."},
		"provider": {"type": "string", "description": "LLM provider id for the subagent. Set it with model only when the task requires a specific model. Use a provider id listed by list_subagent_models."},
		"model": {"type": "string", "description": "Model id within that provider; requires provider."},
		"reasoning_effort": {"type": "string", "description": "Reasoning effort id; requires provider and model. Omit to use that model's default effort."}
	},
	"required": ["description", "prompt"]
}`
