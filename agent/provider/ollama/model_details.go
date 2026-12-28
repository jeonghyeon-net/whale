package ollama

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"slices"
	"strconv"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type modelDetails struct {
	Capabilities []capability              `json:"capabilities"`
	ModelInfo    map[string]jsontext.Value `json:"model_info"`
	Thinking     struct {
		Values []jsontext.Value `json:"values"`
	} `json:"thinking"`
}

type capability string

func (p *Provider) modelDetails(ctx context.Context, id session.ModelID) (modelDetails, error) {
	body, err := json.Marshal(map[string]session.ModelID{"model": id})
	if err != nil {
		return {}, err
	}
	question := question{method: http.MethodPost, path: "/api/show", body: body}
	answer, err := p.askAnyAccount(ctx, question)
	if err != nil {
		return {}, err
	}
	var details modelDetails
	if err := json.Unmarshal(answer, &details); err != nil {
		return {}, unexpectedAnswer(question, err)
	}
	return details, nil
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
		return loop.Effort(protocol.ReasoningEffortNone)
	}
	json.Unmarshal(value, &effort)
	return effort
}
