package ollama

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"slices"
	"strconv"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type modelDetails struct {
	Capabilities []capability `json:"capabilities"`
	Details      struct {
		Format string `json:"format"`
	} `json:"details"`
	ModelInfo map[string]jsontext.Value `json:"model_info"`
	Thinking  struct {
		Values []jsontext.Value `json:"values"`
	} `json:"thinking"`
}

type capability string

func (p *Provider) modelDetails(ctx context.Context, id session.ModelID) ([]answered[modelDetails], error) {
	body, err := json.Marshal(map[string]session.ModelID{"model": id})
	if err != nil {
		return nil, err
	}
	return p.askAll[modelDetails](ctx, {method: http.MethodPost, path: "/api/show", body: body})
}

func (d modelDetails) contextTokens() int {
	var architecture string
	json.Unmarshal(d.ModelInfo["general.architecture"], &architecture)
	tokens, _ := strconv.Atoi(string(d.ModelInfo[architecture+".context_length"]))
	return tokens
}

func (d modelDetails) seesImages() bool {
	return slices.Contains(d.Capabilities, "vision")
}

func (d modelDetails) efforts() []loop.Effort {
	var efforts []loop.Effort
	for _, value := range d.Thinking.Values {
		efforts = append(efforts, effortOf(value))
	}
	return slices.DeleteFunc(efforts, func(effort loop.Effort) bool { return effort == "" })
}

func effortOf(value jsontext.Value) (effort loop.Effort) {
	if string(value) == "false" {
		return loop.Effort(chat.ReasoningEffortNone)
	}
	json.Unmarshal(value, &effort)
	return effort
}
