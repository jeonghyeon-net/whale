package ollama

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer struct {
	draft    *draft
	calls    chat.AssistantMessageBuilder
	usage    chat.Usage
	cutShort bool
}

func (t turn) ask(ctx context.Context, account account) (loop.Reply, *chat.Error) {
	endpoint := chat.Endpoint{
		URL:        account.URL + "/v1/chat/completions",
		Header:     account.header(),
		MaxSilence: t.model.provider.maxSilence,
	}
	answer := &answer{draft: t.draft}
	var failure *chat.Error
	for chunk, err := range endpoint.Stream(ctx, t.request) {
		answer.add(chunk)
		failure = err
	}
	if failure != nil {
		return {}, failure
	}
	return answer.reply(), nil
}

func (a *answer) add(chunk chat.Chunk) {
	for _, choice := range chunk.Choices {
		a.draft.add({Text: choice.Delta.Content, Reasoning: choice.Delta.Reasoning})
		a.calls.Add({ToolCalls: choice.Delta.ToolCalls})
		a.cutShort = a.cutShort || choice.FinishReason.CutsShort()
	}
	if chunk.Usage != (chat.Usage{}) {
		a.usage = chunk.Usage
	}
}

func (a *answer) reply() loop.Reply {
	message := a.draft.message()
	if !a.cutShort {
		for _, call := range a.calls.Message().ToolCalls {
			message.ToolCalls = append(message.ToolCalls, receivedCall(call))
		}
	}
	message.ContextTokens = a.usage.PromptTokens + a.usage.CompletionTokens
	usage := loop.Usage{
		InputTokens:  a.usage.PromptTokens,
		CachedTokens: a.usage.PromptTokensDetails.CachedTokens,
		OutputTokens: a.usage.CompletionTokens,
	}
	return {Message: message, Usage: usage, CutShort: a.cutShort}
}

func receivedCall(call chat.ToolCall) session.ToolCall {
	return {
		ID:        session.ToolCallID(call.ID),
		Name:      session.ToolName(call.Function.Name),
		Arguments: session.EncodedJSON(call.Function.Arguments),
	}
}
