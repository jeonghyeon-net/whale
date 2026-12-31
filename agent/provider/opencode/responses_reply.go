package opencode

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type responsesAnswer struct {
	draft    *draft
	items    []responses.OutputItem
	calls    []session.ToolCall
	response responses.Response
}

func (t turn) askResponses(ctx context.Context, offer offer) (loop.Reply, loop.Failure) {
	origin := offer.lastOrigin(t.request.Context.Messages)
	reply, failure := t.sendResponses(ctx, offer, origin)
	if isUnreadableReasoning(failure) {
		t.draft.restart()
		reply, failure = t.sendResponses(ctx, offer, origin.next())
	}
	if failure != nil {
		return {}, failure
	}
	return reply, nil
}

func (t turn) sendResponses(ctx context.Context, offer offer, origin origin) (loop.Reply, *responses.Error) {
	endpoint := responses.Endpoint{
		URL:        offer.account.service().url + "/openai/v1/responses",
		Header:     offer.account.sessionHeader(t.request.SessionID),
		MaxSilence: t.model.provider.maxSilence,
	}
	answer := &responsesAnswer{draft: t.draft}
	var failure *responses.Error
	for event, err := range endpoint.Stream(ctx, t.responsesRequest(offer.model, origin)) {
		answer.add(event)
		failure = err
	}
	return answer.reply(origin), failure
}

func (a *responsesAnswer) add(event responses.Event) {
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

func (a *responsesAnswer) separate(next responses.OutputItemType) {
	if next == responses.OutputItemMessage && a.draft.text.Len() > 0 {
		a.draft.add({Text: "\n\n"})
	}
}

func (a *responsesAnswer) addItem(item responses.OutputItem) {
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

func (a *responsesAnswer) reply(origin origin) loop.Reply {
	message := a.draft.message()
	cutShort := a.response.CutShort()
	if !cutShort {
		message.ToolCalls = a.calls
		message.ProviderData = providerData{Origin: origin, OutputItems: a.items}.encode()
	}
	usage := a.response.Usage
	message.ContextTokens = usage.InputTokens + usage.OutputTokens
	return {
		Message:  message,
		Usage:    {InputTokens: usage.InputTokens, CachedTokens: usage.InputTokensDetails.CachedTokens, OutputTokens: usage.OutputTokens},
		CutShort: cutShort,
	}
}
