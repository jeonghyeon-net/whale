package openai_chat_completions

import (
	"cmp"
	"encoding/json/jsontext"
	"strings"
)

type toolCallBuilder struct {
	index        int
	id           ToolCallID
	name         ToolName
	arguments    strings.Builder
	extraContent jsontext.Value
}

func (b *toolCallBuilder) continuesWith(delta ToolCallDelta) bool {
	return b.index == delta.Index && (delta.ID == "" || delta.ID == b.id)
}

func (b *toolCallBuilder) add(delta ToolCallDelta) {
	b.name = cmp.Or(b.name, delta.Function.Name)
	b.arguments.WriteString(delta.Function.ArgumentsFragment)
	if delta.ExtraContent != nil {
		b.extraContent = delta.ExtraContent
	}
}

func (b *toolCallBuilder) build() ToolCall {
	arguments := cmp.Or(b.arguments.String(), "{}")
	return {
		ID:           b.id,
		Function:     {Name: b.name, Arguments: EncodedJSON(arguments)},
		ExtraContent: b.extraContent,
	}
}
