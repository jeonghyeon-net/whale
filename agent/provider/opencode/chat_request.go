package opencode

import (
	"cmp"

	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (t turn) chatRequest(model catalogModel) chat.Request {
	return {
		Model:               chat.ModelID(t.model.choice.ID),
		PromptCacheKey:      string(t.request.SessionID),
		Messages:            chatMessages(t.request.Context, model),
		Tools:               chatTools(t.request.Context.Setup.Tools),
		ReasoningEffort:     chat.ReasoningEffort(t.model.choice.Effort),
		MaxCompletionTokens: cmp.Or(t.request.MaxTokens, model.requiredMaxTokens()),
	}
}

func chatTools(definitions []session.ToolDefinition) []chat.Tool {
	var tools []chat.Tool
	for _, one := range definitions {
		tools = append(tools, {Function: {Name: chat.ToolName(one.Name), Description: one.Description, Parameters: one.Parameters}})
	}
	return tools
}
