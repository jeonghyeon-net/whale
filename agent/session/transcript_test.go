package session

import (
	"slices"
	"testing"
)

func TestTranscriptIncludesInheritedMessages(t *testing.T) {
	parent := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, parent, userText("question"), assistantCalls("answer", "1"), toolResult("1", "output"))
	forked, err := parent.ForkForUser(testOptions(instantSummary))
	mustNot(t, err)
	defer forked.Close()
	mustAppend(t, parent, userText("after the fork"))
	mustAppend(t, forked, userText(reminderStart), userText("fork question"))
	var said []string
	for one, err := range Transcript(forked.Path()) {
		mustNot(t, err)
		said = append(said, string(one.Speaker)+": "+one.Text)
	}
	if !slices.Equal(said, []string{"User: question", "Assistant: answer", "Tool result: output", "User: fork question"}) {
		t.Fatalf("got %q", said)
	}
	if ID(parent.Path()) == ID(forked.Path()) {
		t.Fatal("the fork has the id of its parent")
	}
}

func TestTranscriptLeavesOutNotices(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	hook := userText("[SessionStart hook]\nloaded the context")
	hook.IsNotice = true
	mustAppend(t, created, hook, userText("question"))
	var said []string
	for one, err := range Transcript(created.Path()) {
		mustNot(t, err)
		said = append(said, string(one.Speaker)+": "+one.Text)
	}
	if !slices.Equal(said, []string{"User: question"}) {
		t.Fatalf("got %q", said)
	}
}
