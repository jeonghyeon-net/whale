package loop

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"regexp"
	"slices"
	"uuid"

	"github.com/jeonghyeon-net/whale/agent/session"
)

var unusableInName = regexp.MustCompile(`[^a-zA-Z0-9_-]|^$`)

func withUsableCalls(message session.AssistantMessage) session.AssistantMessage {
	usable := make([]session.ToolCall, 0, len(message.ToolCalls))
	for _, call := range message.ToolCalls {
		usable = append(usable, usableCall(call, usable))
	}
	if !slices.Equal(usable, message.ToolCalls) {
		message.ToolCalls, message.ProviderData = usable, nil
	}
	return message
}

func usableCall(call session.ToolCall, earlier []session.ToolCall) session.ToolCall {
	hasSameID := func(other session.ToolCall) bool { return other.ID == call.ID }
	if call.ID == "" || slices.ContainsFunc(earlier, hasSameID) {
		call.ID = session.ToolCallID("call_" + uuid.New().String())
	}
	call.Name = session.ToolName(unusableInName.ReplaceAllString(string(call.Name), "_"))
	arguments := jsontext.Value(call.Arguments)
	if !arguments.IsValid() || arguments.Kind() != '{' {
		call.Arguments = brokenArguments(call.Arguments)
	}
	return call
}

func brokenArguments(received session.EncodedJSON) session.EncodedJSON {
	encoded, _ := json.Marshal(map[string]string{"not_a_json_object": string(received)}, jsontext.AllowInvalidUTF8(true))
	return session.EncodedJSON(encoded)
}
