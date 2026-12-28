package list_subagent_models

import (
	"context"
	"encoding/json/jsontext"
)

type Tool struct {
	Models Models
}

type Models interface {
	Describe(ctx context.Context, provider, model string) (string, error)
}

func (Tool) Name() string               { return "list_subagent_models" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Inspect the routes available for explicit subagent model selection. No arguments: authorized providers. `provider`: that provider's authorized models. `provider` + `model`: that model and its reasoning efforts."

const parameters = `{
	"type": "object",
	"properties": {
		"provider": {"type": "string", "description": "Provider id from the no-argument listing."},
		"model": {"type": "string", "description": "Exact model id; requires provider."}
	}
}`
