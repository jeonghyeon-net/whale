package list_agents

import (
	"context"
	"encoding/json/jsontext"
)

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return t.Agents.List(), nil
}
