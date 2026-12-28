package ollama

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func sessionToolCalls(calls []protocol.ToolCall) []session.ToolCall {
	var converted []session.ToolCall
	for _, call := range calls {
		converted = append(converted, sessionToolCall(call))
	}
	return converted
}

func sessionToolCall(call protocol.ToolCall) session.ToolCall {
	return {
		ID:        session.ToolCallID(call.ID),
		Name:      session.ToolName(call.Function.Name),
		Arguments: session.EncodedJSON(call.Function.Arguments),
	}
}

func protocolToolCalls(calls []session.ToolCall) []protocol.ToolCall {
	var converted []protocol.ToolCall
	for _, call := range calls {
		function := protocol.FunctionCall{Name: protocol.ToolName(call.Name), Arguments: acceptedArguments(call.Arguments)}
		converted = append(converted, {ID: protocol.ToolCallID(call.ID), Function: function})
	}
	return converted
}

func acceptedArguments(arguments session.EncodedJSON) protocol.EncodedJSON {
	value := jsontext.Value(arguments)
	if value.IsValid() && value.Kind() == '{' {
		return protocol.EncodedJSON(arguments)
	}
	wrapped, _ := json.Marshal(map[string]string{"invalid_arguments": string(arguments)}, jsontext.AllowInvalidUTF8(true))
	return protocol.EncodedJSON(wrapped)
}
