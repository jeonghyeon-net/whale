package session

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

var testSetup = Setup{System: "system", Tools: []ToolDefinition{{Name: "bash", Description: "run", Parameters: []byte(`{"type":"object"}`)}}}

func testOptions(summarize Summarize) Options {
	return {ContextTokens: 12_000, OutputTokens: 2_000, Summarize: summarize}
}

func instantSummary(_ context.Context, request SummaryRequest) (string, error) {
	return fmt.Sprintf("summary of %d messages", len(request.Context.Messages)), nil
}

func mustCreate(t testing.TB, options Options) *Session {
	t.Helper()
	created, err := Create(t.TempDir(), "/work", testSetup, options)
	mustNot(t, err)
	t.Cleanup(func() { created.Close() })
	return created
}

func mustNot(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func mustAppend(t testing.TB, s *Session, messages ...Message) {
	t.Helper()
	for _, message := range messages {
		mustNot(t, s.Append(message))
	}
}

func mustContext(t testing.TB, s *Session) Context {
	t.Helper()
	got, err := s.Context(t.Context())
	mustNot(t, err)
	return got
}

func assistantCalls(text string, ids ...ToolCallID) AssistantMessage {
	message := AssistantMessage{Model: "model", Text: text}
	for _, id := range ids {
		message.ToolCalls = append(message.ToolCalls, ToolCall{ID: id, Name: "bash", Arguments: `{"command": "ls"}`})
	}
	return message
}

func toolResult(id ToolCallID, text string) ToolResult {
	return {CallID: id, Content: []Content{{Text: text}}}
}

func allText(messages []Message) string {
	var text strings.Builder
	for _, message := range messages {
		fmt.Fprintf(&text, "%+v\n", message)
	}
	return text.String()
}

func wantSame(t testing.TB, got, want Context) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got:\n%.3000s\nwant:\n%.3000s", allText(got.Messages), allText(want.Messages))
	}
}

func reloaded(t testing.TB, s *Session) Context {
	t.Helper()
	conversation, err := load(s.folder, s.name, s.log.size)
	mustNot(t, err)
	copied := &Session{folder: s.folder, name: s.name, conversation: conversation}
	return copied.contextUntil(len(conversation.entries))
}
