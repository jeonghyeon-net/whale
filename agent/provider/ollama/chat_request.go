package ollama

import (
	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func (m *Model) chatRequest(request loop.Request) protocol.Request {
	return {
		Model:           protocol.ModelID(m.choice.ID),
		Messages:        m.chatMessages(request.Context),
		Tools:           protocolTools(request.Context.Setup.Tools),
		ReasoningEffort: protocol.ReasoningEffort(m.choice.Effort),
		MaxTokens:       request.MaxTokens,
		PromptCacheKey:  string(request.SessionID),
	}
}

func protocolTools(definitions []session.ToolDefinition) []protocol.Tool {
	var tools []protocol.Tool
	for _, definition := range definitions {
		tools = append(tools, protocolTool(definition))
	}
	return tools
}

func protocolTool(definition session.ToolDefinition) protocol.Tool {
	function := protocol.Function{
		Name:        protocol.ToolName(definition.Name),
		Description: definition.Description,
		Parameters:  definition.Parameters,
	}
	return {Function: function}
}
