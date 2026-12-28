package opencode

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const providerName = "opencode"

type providerData struct {
	Provider     string                                `json:"provider"`
	Origin       origin                                `json:"origin,omitzero"`
	OutputItems  []responses.OutputItem                `json:"output_items,omitempty"`
	ExtraContent map[session.ToolCallID]jsontext.Value `json:"extra_content,omitempty"`
}

func (d providerData) encode() jsontext.Value {
	d.Provider = providerName
	encoded, err := json.Marshal(d, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return nil
	}
	return encoded
}

func readProviderData(message session.AssistantMessage, model session.ModelID) (data providerData, isOwn bool) {
	err := json.Unmarshal(message.ProviderData, &data)
	if err != nil || data.Provider != providerName || message.Model != model {
		return {}, false
	}
	return data, true
}
