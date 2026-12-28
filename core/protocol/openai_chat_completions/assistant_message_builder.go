package openai_chat_completions

import (
	"strings"
)

type AssistantMessageBuilder struct {
	content          strings.Builder
	refusal          strings.Builder
	reasoningContent strings.Builder
	reasoning        strings.Builder
	toolCalls        []*toolCallBuilder
}

func (b *AssistantMessageBuilder) Add(delta Delta) {
	b.content.WriteString(delta.Content)
	b.refusal.WriteString(delta.Refusal)
	b.reasoningContent.WriteString(delta.ReasoningContent)
	b.reasoning.WriteString(delta.Reasoning)
	for _, toolCall := range delta.ToolCalls {
		b.toolCall(toolCall).add(toolCall)
	}
}

func (b *AssistantMessageBuilder) Message() AssistantMessage {
	message := AssistantMessage{
		Content:   b.content.String(),
		Refusal:   b.refusal.String(),
		Reasoning: b.reasoning.String(),
	}
	if b.reasoningContent.Len() > 0 {
		message.ReasoningContent = new(b.reasoningContent.String())
	}
	for _, toolCall := range b.toolCalls {
		message.ToolCalls = append(message.ToolCalls, toolCall.build())
	}
	return message
}

func (b *AssistantMessageBuilder) toolCall(delta ToolCallDelta) *toolCallBuilder {
	i := len(b.toolCalls) - 1
	for i >= 0 && !b.toolCalls[i].continuesWith(delta) {
		i--
	}
	if i >= 0 {
		return b.toolCalls[i]
	}
	created := &toolCallBuilder{index: delta.Index, id: delta.ID}
	b.toolCalls = append(b.toolCalls, created)
	return created
}
