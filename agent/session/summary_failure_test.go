package session

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

type signedOut struct{}

func (signedOut) Error() string        { return "sign in again" }
func (signedOut) Retryable() bool      { return false }
func (signedOut) ContextTooLong() bool { return false }

func fillUp(t *testing.T, s *Session) {
	t.Helper()
	for range 5 {
		mustAppend(t, s, userText(strings.Repeat("a", 6_000)), assistantCalls("answer"))
	}
}

func TestSignInProblemsDoNotCutTheConversation(t *testing.T) {
	s := mustCreate(t, testOptions(func(context.Context, SummaryRequest) (string, error) { return "", signedOut{} }))
	fillUp(t, s)
	for range 10 {
		_, err := s.Context(t.Context())
		wantSignedOut(t, err)
	}
	if len(s.conversation.summaries) != 0 || len(s.conversation.entries) != 10 {
		t.Fatal("the conversation was cut")
	}
}

func wantSignedOut(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, signedOut{}) {
		t.Fatalf("got %v", err)
	}
}

func TestAnotherModelDoesNotWaitForTheOldSummary(t *testing.T) {
	forever := func(ctx context.Context, _ SummaryRequest) (string, error) { <-ctx.Done(); return "", ctx.Err() }
	s := mustCreate(t, testOptions(forever))
	mustAppend(t, s, userText(strings.Repeat("a", 6_000)), assistantCalls("answer"), userText(strings.Repeat("a", 12_000)), assistantCalls("answer"))
	mustContext(t, s)
	if s.work == nil {
		t.Fatal("no summary was started")
	}
	mustNot(t, s.ChangeModel(testOptions(instantSummary), testSetup))
	fillUp(t, s)
	mustContext(t, s)
}

func TestNoticesDoNotPushOutUserMessages(t *testing.T) {
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("start"), assistantCalls("ok"), userText("never touch prod"), assistantCalls("ok"))
	for range 40 {
		mustAppend(t, s, UserMessage{Content: []Content{{Text: strings.Repeat("notice ", 60)}}, IsNotice: true}, assistantCalls("noted"))
	}
	mustNot(t, s.Compact(t.Context()))
	if kept := strings.Join(s.conversation.summaries[0].summary.UserMessages, "\n"); kept != "start\nnever touch prod" {
		t.Fatalf("kept %.300q", kept)
	}
}

func TestOpenWithOneDamagedLineAfterSummaries(t *testing.T) {
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("start"))
	for step := 0; len(s.conversation.summaries) < 2; step++ {
		runSteps(t, s, step, 1)
	}
	path := s.Path()
	mustNot(t, s.Close())
	whole, err := os.ReadFile(path)
	mustNot(t, err)
	lines := bytes.SplitAfter(whole, []byte("\n"))
	for index := 1; index < len(lines)-1; index++ {
		mustNot(t, os.WriteFile(path, damaged(lines, index), 0o600))
		opened, err := Open(path, testOptions(instantSummary))
		mustNot(t, err)
		mustNot(t, opened.Close())
	}
}

func damaged(lines [][]byte, broken int) []byte {
	copied := bytes.Clone(bytes.Join(lines, nil))
	start := len(bytes.Join(lines[:broken], nil))
	for at := range len(lines[broken]) - 1 {
		copied[start+at] = 'x'
	}
	return copied
}

func TestManyParallelResultsLeaveRoomForAMessage(t *testing.T) {
	s := mustCreate(t, testOptions(instantSummary))
	ids := make([]ToolCallID, 200)
	for index := range ids {
		ids[index] = ToolCallID(strings.Repeat("i", index+1))
	}
	mustAppend(t, s, userText("start"), assistantCalls("many", ids...))
	for _, id := range ids {
		mustAppend(t, s, toolResult(id, strings.Repeat("result ", 1_000)))
	}
	mustAppend(t, s, userText(strings.Repeat("next ", 2_000)))
	if tokens := s.conversation.unreadTokens(); tokens > s.limits.mustSummarize() {
		t.Fatalf("%d tokens are unread", tokens)
	}
}
