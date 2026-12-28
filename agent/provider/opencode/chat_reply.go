package opencode

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"maps"
	"uuid"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type chatAnswer struct {
	draft    *draft
	calls    chat.AssistantMessageBuilder
	usage    chat.Usage
	cutShort bool
}

func (t turn) askChat(ctx context.Context, offer offer) (loop.Reply, loop.Failure) {
	endpoint := chat.Endpoint{
		URL:        offer.account.service().url + "/openai/v1/chat/completions",
		Header:     offer.account.sessionHeader(t.request.SessionID),
		MaxSilence: t.model.provider.maxSilence,
	}
	answer := &chatAnswer{draft: t.draft}
	var failure *chat.Error
	for chunk, err := range endpoint.Stream(ctx, t.chatRequest(offer.model)) {
		answer.add(chunk)
		failure = err
	}
	if failure != nil {
		return {}, failure
	}
	return answer.reply(), nil
}

func (a *chatAnswer) add(chunk chat.Chunk) {
	for _, choice := range chunk.Choices {
		delta := choice.Delta
		a.draft.add({Text: delta.Content + delta.Refusal, Reasoning: delta.ReasoningText()})
		a.calls.Add({ToolCalls: delta.ToolCalls})
		a.cutShort = a.cutShort || choice.FinishReason == chat.FinishReasonLength
	}
	if chunk.Usage != (chat.Usage{}) {
		a.usage = chunk.Usage
	}
}

func (a *chatAnswer) reply() loop.Reply {
	message := a.draft.message()
	extraContent := map[session.ToolCallID]jsontext.Value{}
	for _, call := range a.calls.Message().ToolCalls {
		received := receivedChatCall(call)
		message.ToolCalls = append(message.ToolCalls, received)
		extraContent[received.ID] = call.ExtraContent
	}
	maps.DeleteFunc(extraContent, func(_ session.ToolCallID, value jsontext.Value) bool { return value == nil })
	message.ProviderData = providerData{ExtraContent: extraContent}.encode()
	message.ContextTokens = a.usage.PromptTokens + a.usage.CompletionTokens
	usage := loop.Usage{
		InputTokens:  a.usage.PromptTokens,
		CachedTokens: a.usage.CachedTokens(),
		OutputTokens: a.usage.CompletionTokens,
	}
	return {Message: message, Usage: usage, CutShort: a.cutShort}
}

func receivedChatCall(call chat.ToolCall) session.ToolCall {
	return {
		ID:        session.ToolCallID(cmp.Or(string(call.ID), uuid.New().String())),
		Name:      session.ToolName(call.Function.Name),
		Arguments: session.EncodedJSON(call.Function.Arguments),
	}
}
