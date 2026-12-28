package openai

import (
	"encoding/json/v2"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type providerData struct {
	Origin      origin                        `json:"origin"`
	StartsFresh bool                          `json:"starts_fresh,omitzero"`
	Items       []openai_responses.OutputItem `json:"items"`
}

func (d providerData) encode() []byte {
	data, _ := json.Marshal(d, acceptSloppyJSON)
	return data
}

func (h *history) read(message session.AssistantMessage) (providerData, bool) {
	var found providerData
	if h.origin == "" || message.Model != h.model || len(message.ProviderData) == 0 {
		return {}, false
	}
	err := json.Unmarshal(message.ProviderData, &found, acceptSloppyJSON)
	return found, err == nil && found.Origin == h.origin
}
