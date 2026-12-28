package openai

import (
	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer struct {
	draft    *draft
	items    []responses.OutputItem
	calls    []session.ToolCall
	response responses.Response
}

func (a *answer) add(event responses.Event) {
	switch event := event.(type) {
	case responses.TextDelta:
		a.draft.add({Text: event.Text})
	case responses.RefusalDelta:
		a.draft.add({Text: event.Text})
	case responses.ReasoningDelta:
		a.draft.add({Reasoning: event.Text})
	case responses.OutputItemAdded:
		a.separate(event.Item.Type)
	case responses.OutputItemDone:
		a.addItem(event.Item)
	case responses.ResponseDone:
		a.response = event.Response
	}
}

func (a *answer) separate(next responses.OutputItemType) {
	if next == responses.OutputItemMessage && a.draft.text.Len() > 0 {
		a.draft.add({Text: "\n\n"})
	}
}

func (a *answer) addItem(item responses.OutputItem) {
	a.items = append(a.items, item)
	if item.Type == responses.OutputItemFunctionCall {
		a.calls = append(a.calls, receivedCall(item.FunctionCall))
	}
}

func receivedCall(call responses.FunctionCall) session.ToolCall {
	return {
		ID:        session.ToolCallID(call.CallID),
		Name:      session.ToolName(call.Name),
		Arguments: session.EncodedJSON(call.Arguments),
	}
}

func (a *answer) reply(origin origin, startsFresh bool) loop.Reply {
	message := a.draft.message()
	if a.response.Status != responses.ResponseIncomplete {
		message.ToolCalls = a.calls
		message.ProviderData = a.providerData(origin, startsFresh)
	}
	usage := a.response.Usage
	message.ContextTokens = usage.InputTokens + usage.OutputTokens
	return {
		Message:  message,
		Usage:    {InputTokens: usage.InputTokens, CachedTokens: usage.InputTokensDetails.CachedTokens, OutputTokens: usage.OutputTokens},
		CutShort: a.response.IncompleteDetails.Reason == responses.IncompleteMaxOutputTokens,
	}
}

func (a *answer) providerData(origin origin, startsFresh bool) []byte {
	if a.draft.text.Len() == 0 && len(a.calls) == 0 {
		return nil
	}
	return providerData{Origin: origin, StartsFresh: startsFresh, Items: a.items}.encode()
}
