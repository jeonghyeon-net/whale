package session

import (
	"strings"
	"testing"
)

func TestTranscriptReadsMessagesAndForkLineage(t *testing.T) {
	root := t.TempDir()
	parent, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	defer parent.Close()
	mustAppend(t, parent, userText("first question"))
	mustAppend(t, parent, AssistantMessage{Text: "first answer", ToolCalls: []ToolCall{{ID: "c1", Name: "read", Arguments: `{"file_path":"a"}`}}})
	mustAppend(t, parent, ToolResult{CallID: "c1", Content: []Content{{Text: "file content"}}})
	forked, err := parent.ForkSession(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	mustAppend(t, forked, userText("fork question"))
	mustAppend(t, forked, AssistantMessage{Text: "fork answer"})

	entries, err := Transcript(forked.Path())
	mustNot(t, err)
	if len(entries) < 5 {
		t.Fatalf("got %d entries: %+v", len(entries), entries)
	}
	var texts []string
	for _, entry := range entries {
		texts = append(texts, entry.Role+":"+entry.Text)
	}
	all := strings.Join(texts, "\n")
	for _, want := range []string{"user:first question", "assistant:first answer", "tool:file content", "user:fork question", "assistant:fork answer"} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q in %q", want, all)
		}
	}
	if SessionID(parent.Path()) == SessionID(forked.Path()) {
		t.Fatal("parent and fork ids should differ")
	}
}
