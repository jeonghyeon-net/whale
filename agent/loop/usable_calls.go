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
	calls := message.ToolCalls
	if len(calls) == 0 {
		return message
	}
	single := len(calls) == 1
	var seen map[session.ToolCallID]struct{}
	if !single {
		seen = make(map[session.ToolCallID]struct{}, len(calls))
	}
	var usable []session.ToolCall
	for index, call := range calls {
		fixed := call
		duplicate := false
		if !single && fixed.ID != "" {
			_, duplicate = seen[fixed.ID]
		}
		if fixed.ID == "" || duplicate {
			fixed.ID = session.ToolCallID("call_" + uuid.New().String())
		}
		if !single {
			seen[fixed.ID] = struct{}{}
		}
		if !usableToolName(string(fixed.Name)) {
			fixed.Name = session.ToolName(unusableInName.ReplaceAllString(string(fixed.Name), "_"))
		}
		arguments := jsontext.Value(fixed.Arguments)
		if !arguments.IsValid() || arguments.Kind() != '{' {
			fixed.Arguments = brokenArguments(fixed.Arguments)
		}
		if usable == nil && fixed != call {
			usable = slices.Clone(calls)
		}
		if usable != nil {
			usable[index] = fixed
		}
	}
	if usable != nil {
		message.ToolCalls, message.ProviderData = usable, nil
	}
	return message
}

func usableToolName(name string) bool {
	if name == "" {
		return false
	}
	for index := range len(name) {
		character := name[index]
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

func brokenArguments(received session.EncodedJSON) session.EncodedJSON {
	encoded, _ := json.Marshal(map[string]string{"not_a_json_object": string(received)}, jsontext.AllowInvalidUTF8(true))
	return session.EncodedJSON(encoded)
}
