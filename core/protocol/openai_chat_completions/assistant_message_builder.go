package openai_chat_completions

import (
	"slices"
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
		Content:          b.content.String(),
		Refusal:          b.refusal.String(),
		ReasoningContent: b.reasoningContent.String(),
		Reasoning:        b.reasoning.String(),
	}
	for _, toolCall := range b.toolCalls {
		message.ToolCalls = append(message.ToolCalls, toolCall.build())
	}
	return message
}

func (b *AssistantMessageBuilder) toolCall(delta ToolCallDelta) *toolCallBuilder {
	i := slices.IndexFunc(b.toolCalls, func(t *toolCallBuilder) bool { return t.continuesWith(delta) })
	if i >= 0 {
		return b.toolCalls[i]
	}
	created := &toolCallBuilder{index: delta.Index, id: delta.ID}
	b.toolCalls = append(b.toolCalls, created)
	return created
}
