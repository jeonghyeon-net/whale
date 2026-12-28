package loop

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestBrokenCallsBecomeValid(t *testing.T) {
	broken := session.AssistantMessage{ProviderData: jsontext.Value(`{}`), ToolCalls: []session.ToolCall{
		{ID: "same", Name: "bash", Arguments: `{"command": "ls`},
		{ID: "same", Name: "functions.bash", Arguments: `[]`},
		{Arguments: "\xff"},
	}}
	usable := withUsableCalls(broken)
	names := []session.ToolName{"bash", "functions_bash", "_"}
	ids := make(map[session.ToolCallID]bool)
	for index, call := range usable.ToolCalls {
		ids[call.ID] = true
		expectUsable(t, call, names[index])
	}
	if len(ids) != 3 || ids[""] || usable.ProviderData != nil {
		t.Errorf("got %+v", usable)
	}
}

func expectUsable(t *testing.T, call session.ToolCall, name session.ToolName) {
	t.Helper()
	arguments := jsontext.Value(call.Arguments)
	if arguments.Kind() != '{' || !arguments.IsValid() || call.Name != name {
		t.Errorf("got %+v", call)
	}
}

func TestGoodCallsStayAsTheyAre(t *testing.T) {
	good := session.AssistantMessage{ProviderData: jsontext.Value(`{}`), ToolCalls: []session.ToolCall{{ID: "1", Name: "mcp__a-b", Arguments: ` {"a": 1} `}}}
	if usable := withUsableCalls(good); usable.ToolCalls[0] != good.ToolCalls[0] || usable.ProviderData == nil {
		t.Errorf("got %+v", usable)
	}
}
