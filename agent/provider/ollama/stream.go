package ollama

import (
	"cmp"
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer struct {
	builder      protocol.AssistantMessageBuilder
	usage        protocol.Usage
	finishReason protocol.FinishReason
	show         func(loop.Delta)
}

func (m *Model) stream(ctx context.Context, endpoint protocol.Endpoint, request protocol.Request, show func(loop.Delta)) (loop.Reply, *protocol.Error) {
	answer := answer{show: show}
	var failure *protocol.Error
	for chunk, err := range endpoint.Stream(ctx, request) {
		answer.add(chunk)
		failure = err
	}
	if failure != nil {
		return {Message: m.unfinishedMessage(answer.builder.Message())}, failure
	}
	return m.finishedReply(&answer), nil
}

func (a *answer) add(chunk protocol.Chunk) {
	if chunk.Usage != (protocol.Usage{}) {
		a.usage = chunk.Usage
	}
	for _, choice := range chunk.Choices {
		a.finishReason = cmp.Or(choice.FinishReason, a.finishReason)
		a.addDelta(choice.Delta)
	}
}

func (a *answer) addDelta(delta protocol.Delta) {
	a.builder.Add(delta)
	if delta.Content != "" || delta.Reasoning != "" {
		a.show({Text: delta.Content, Reasoning: delta.Reasoning})
	}
}

func (m *Model) unfinishedMessage(message protocol.AssistantMessage) session.AssistantMessage {
	return {Model: m.choice.ID, Text: message.Content, Reasoning: message.Reasoning}
}

func (m *Model) finishedReply(answer *answer) loop.Reply {
	built := answer.builder.Message()
	message := m.unfinishedMessage(built)
	message.ToolCalls = sessionToolCalls(built.ToolCalls)
	message.ContextTokens = answer.usage.PromptTokens + answer.usage.CompletionTokens
	return {
		Message:  message,
		Usage:    loopUsage(answer.usage),
		CutShort: answer.finishReason == protocol.FinishReasonLength,
	}
}

func loopUsage(usage protocol.Usage) loop.Usage {
	return {
		InputTokens:  usage.PromptTokens,
		CachedTokens: usage.CachedTokens(),
		OutputTokens: usage.CompletionTokens,
	}
}
