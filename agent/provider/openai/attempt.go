package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	minOutputTokens                                = 16
	unreadableReasoning openai_responses.ErrorCode = "invalid_encrypted_content"
)

type attempt struct {
	model       *Model
	settings    accountSettings
	request     loop.Request
	screen      *screen
	startsFresh bool
}

func (a attempt) run(ctx context.Context) (loop.Reply, *openai_responses.Error) {
	reply, failure := a.send(ctx)
	if failure == nil || failure.Code != unreadableReasoning {
		return reply, failure
	}
	a.startsFresh = true
	return a.send(ctx)
}

func (a attempt) send(ctx context.Context) (loop.Reply, *openai_responses.Error) {
	a.screen.restart()
	request, err := a.convert()
	if err != nil {
		return {}, {Kind: openai_responses.ErrorKindInvalidRequest, Message: err.Error(), Cause: err}
	}
	provider := a.model.provider
	endpoint := openai_responses.Endpoint{
		URL:        provider.baseURL + "/responses",
		Header:     a.settings.header(),
		MaxSilence: provider.options.MaxSilenceSeconds.duration(),
	}
	received := answer{screen: a.screen}
	for event, failure := range endpoint.Stream(ctx, request) {
		received.add(event)
		received.failure = failure
	}
	if received.failure != nil {
		return {Message: received.partial(a.model.choice.ID)}, received.failure
	}
	return a.reply(received), nil
}

func (a attempt) convert() (openai_responses.Request, error) {
	setup := a.request.Context.Setup
	converted := openai_responses.Request{
		Model:          openai_responses.ModelID(a.model.choice.ID),
		Instructions:   setup.System,
		Input:          a.history().convert(a.request.Context.Messages),
		PromptCacheKey: acceptedName(string(a.request.SessionID)),
	}
	if effort := a.model.choice.Effort; effort != "" {
		converted.Reasoning = {Effort: openai_responses.ReasoningEffort(effort), Summary: openai_responses.ReasoningSummaryAuto}
		converted.Include = []openai_responses.Include{openai_responses.IncludeEncryptedReasoning}
	}
	if a.settings.ChatGPT != nil {
		return withPlanTools(converted, setup.Tools)
	}
	converted.Tools = convertTools(setup.Tools)
	if a.request.MaxTokens > 0 {
		converted.MaxOutputTokens = max(a.request.MaxTokens, minOutputTokens)
	}
	return converted, nil
}

func (a attempt) history() *history {
	if a.startsFresh {
		return {}
	}
	return {model: a.model.choice.ID, origin: a.settings.origin()}
}

func (a attempt) reply(received answer) loop.Reply {
	message := received.partial(a.model.choice.ID)
	message.ContextTokens = received.usage().InputTokens + received.usage().OutputTokens
	if received.isComplete() {
		message.ToolCalls = received.toolCalls()
		message.ProviderData = a.providerData(received, message)
	}
	return {Message: message, Usage: received.usage(), CutShort: received.isCutShort()}
}

func (a attempt) providerData(received answer, message session.AssistantMessage) []byte {
	if message.Text == "" && len(message.ToolCalls) == 0 {
		return nil
	}
	return providerData{Origin: a.settings.origin(), StartsFresh: a.startsFresh, Items: received.items}.encode()
}
