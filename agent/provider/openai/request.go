package openai

import responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"

const minOutputTokens = 16

func (a attempt) convertRequest() (responses.Request, error) {
	setup, choice := a.request.Context.Setup, a.model.choice
	converted := responses.Request{
		Model:          responses.ModelID(choice.ID),
		Instructions:   setup.System,
		Input:          a.history().convert(a.request.Context.Messages),
		PromptCacheKey: acceptedName(string(a.request.SessionID)),
	}
	if choice.Effort != "" {
		converted.Reasoning = {Effort: responses.ReasoningEffort(choice.Effort), Summary: responses.ReasoningSummaryAuto}
		converted.Include = []responses.Include{responses.IncludeEncryptedReasoning}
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
		return {readsImages: a.model.readsImages}
	}
	return {model: a.model.choice.ID, origin: a.settings.origin(), readsImages: a.model.readsImages}
}
