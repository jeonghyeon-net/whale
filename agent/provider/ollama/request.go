package ollama

import (
	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (m *Model) convertRequest(request loop.Request) chat.Request {
	return {
		Model:           chat.ModelID(m.choice.ID),
		Messages:        m.convertHistory(request.Context),
		Tools:           convertTools(request.Context.Setup.Tools),
		ReasoningEffort: chat.ReasoningEffort(m.choice.Effort),
		MaxTokens:       request.MaxTokens,
		PromptCacheKey:  string(request.SessionID),
	}
}

func convertTools(definitions []session.ToolDefinition) []chat.Tool {
	var tools []chat.Tool
	for _, one := range definitions {
		tools = append(tools, {Function: {Name: chat.ToolName(one.Name), Description: one.Description, Parameters: one.Parameters}})
	}
	return tools
}
