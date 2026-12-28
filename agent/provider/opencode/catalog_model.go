package opencode

import (
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type catalogModel struct {
	ID           session.ModelID `json:"id"`
	Type         modelType       `json:"type"`
	Limit        tokenLimit      `json:"limit"`
	Cost         cost            `json:"cost"`
	Modalities   modalities      `json:"modalities"`
	Capabilities capabilities    `json:"capabilities"`
	API          map[apiKind]api `json:"api"`
}

type modelType string

const modelTypeChat modelType = "chat"

type modalities struct {
	Input []session.MediaType `json:"input"`
}

type capabilities struct {
	Tools struct {
		Supported bool `json:"supported"`
	} `json:"tools"`
	Reasoning struct {
		Efforts []loop.Effort `json:"effort"`
	} `json:"reasoning"`
}

type apiKind string

const (
	apiChatCompletions apiKind = "chat-completions"
	apiResponses       apiKind = "responses"
	apiMessages        apiKind = "messages"
)

type api struct {
	Compatibility struct {
		ReasoningField reasoningField `json:"reasoning_field"`
	} `json:"compatibility"`
}

type reasoningField string

const (
	reasoningFieldContent reasoningField = "reasoning_content"
	reasoningFieldPlain   reasoningField = "reasoning"
)

func (m catalogModel) canChatWithTools() bool {
	return m.Type == modelTypeChat && m.Capabilities.Tools.Supported && m.Limit.Context > 0 && m.Limit.Output > 0
}

func (m catalogModel) speaks(kind apiKind) bool {
	_, speaks := m.API[kind]
	return speaks
}

func (m catalogModel) reasoningField() reasoningField {
	return m.API[apiChatCompletions].Compatibility.ReasoningField
}

func (m catalogModel) requiredMaxTokens() int {
	if m.speaks(apiMessages) && !m.speaks(apiChatCompletions) {
		return m.Limit.withRoomForInput().Output
	}
	return 0
}

func (m catalogModel) canRead(file session.File) bool {
	return len(file.Data) > 0 && slices.Contains(sendableMedia, file.MediaType) && slices.Contains(m.Modalities.Input, file.MediaType)
}

type cost struct {
	Text struct {
		Input  price `json:"input"`
		Output price `json:"output"`
	} `json:"text"`
}

type price struct {
	Price float64 `json:"price"`
}

func (c cost) isFree() bool {
	return c.Text.Input.Price == 0 && c.Text.Output.Price == 0
}
