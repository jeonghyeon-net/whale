package opencode

import (
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (t turn) responsesRequest(model catalogModel, origin origin) responses.Request {
	return {
		Model:           responses.ModelID(t.model.choice.ID),
		Input:           responsesInput(t.request.Context, model, origin),
		Tools:           responsesTools(t.request.Context.Setup.Tools),
		Reasoning:       {Effort: responses.ReasoningEffort(t.model.choice.Effort), Summary: responses.ReasoningSummaryAuto},
		Include:         {responses.IncludeEncryptedReasoning},
		MaxOutputTokens: t.request.MaxTokens,
		PromptCacheKey:  string(t.request.SessionID),
	}
}

func responsesTools(definitions []session.ToolDefinition) []responses.Tool {
	var tools []responses.Tool
	for _, one := range definitions {
		tools = append(tools, {Name: responses.ToolName(one.Name), Description: one.Description, Parameters: one.Parameters})
	}
	return tools
}
