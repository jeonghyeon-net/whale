package openai_chat_completions

import (
	"reflect"
	"testing"
)

func TestBuilderAssemblesToolCalls(t *testing.T) {
	var builder AssistantMessageBuilder
	builder.Add({ToolCalls: {{ID: "a", Function: {Name: "now"}}}})
	builder.Add({ToolCalls: {{ID: "b", Function: {Name: "read", ArgumentsFragment: "{"}}}})
	builder.Add({ToolCalls: {{Function: {ArgumentsFragment: "}"}}}})
	want := []ToolCall{
		{ID: "a", Function: {Name: "now", Arguments: "{}"}},
		{ID: "b", Function: {Name: "read", Arguments: "{}"}},
	}
	if got := builder.Message().ToolCalls; !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}
