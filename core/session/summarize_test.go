package session

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func runSteps(t testing.TB, s *Session, first, count int) {
	t.Helper()
	for number := first; number < first+count; number++ {
		mustContext(t, s)
		id := ToolCallID(fmt.Sprint("call", number))
		mustAppend(t, s, assistantCalls(fmt.Sprint("step ", number), id), toolResult(id, strings.Repeat("output ", 200)))
	}
}

func TestSummariesAreAddedAndThenMerged(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, s, userText("the original goal"))
	mostSummaries, merges := 0, 0
	for step := range 300 {
		before := len(s.conversation.summaries)
		runSteps(t, s, step, 1)
		after := len(s.conversation.summaries)
		mostSummaries = max(mostSummaries, after)
		merges += max(0, before-after)
	}
	if mostSummaries < 3 || merges == 0 {
		t.Fatalf("at most %d summaries, %d merged", mostSummaries, merges)
	}
	if !strings.Contains(allText(mustContext(t, s).Messages), "the original goal") {
		t.Fatal("the original goal is gone")
	}
	wantSame(t, reloaded(t, s), s.contextUntil(len(s.conversation.entries)))
}

func TestSummaryDoesNotBlockTheConversation(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testSummaryDoesNotBlock)
}

func testSummaryDoesNotBlock(t *testing.T) {
	s := mustCreate(t, testOptions(slowSummary))
	mustAppend(t, s, userText("go"))
	started := time.Now()
	steps := 0
	for ; len(s.conversation.summaries) == 0; steps++ {
		runSteps(t, s, steps, 1)
		time.Sleep(20 * time.Second)
	}
	if waited := time.Since(started) - time.Duration(steps)*20*time.Second; waited != 0 {
		t.Fatalf("waited %s for the summary", waited)
	}
	mustNot(t, s.Close())
}

func slowSummary(ctx context.Context, request SummaryRequest) (string, error) {
	select {
	case <-time.After(30 * time.Second):
		return instantSummary(ctx, request)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestBrokenSummarizerDoesNotStopTheSession(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testBrokenSummarizer)
}

func testBrokenSummarizer(t *testing.T) {
	attempts := 0
	s := mustCreate(t, testOptions(func(context.Context, SummaryRequest) (string, error) {
		attempts++
		return "", errors.New("the provider is down")
	}))
	mustAppend(t, s, userText("the original goal"))
	runSteps(t, s, 0, 200)
	got := allText(mustContext(t, s).Messages)
	if !strings.Contains(got, "the original goal") || !strings.Contains(got, excerptIntroduction) {
		t.Fatal("the excerpt is missing")
	}
	if attempts < maxSummaryFailures {
		t.Fatalf("gave up after %d attempts", attempts)
	}
	mustNot(t, s.Close())
}

func TestWaitingForSummaryCanBeCanceled(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testWaitingCanBeCanceled)
}

func testWaitingCanBeCanceled(t *testing.T) {
	s := mustCreate(t, testOptions(slowSummary))
	mustAppend(t, s, userText("go"))
	runSteps(t, s, 0, 3)
	s.ReportOverflow()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, err := s.Context(ctx); err != context.DeadlineExceeded {
		t.Fatalf("got %v", err)
	}
	mustContext(t, s)
	if len(s.conversation.summaries) != 1 {
		t.Fatal("the overflow did not lead to a summary")
	}
	mustNot(t, s.Close())
}

func TestHugeMessagesAreLimited(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, testOptions(instantSummary))
	if err := s.Append(userText(strings.Repeat("a", 1<<20))); err != ErrMessageTooLarge {
		t.Fatalf("got %v", err)
	}
	mustAppend(t, s, userText("go"), assistantCalls("", "a", "b"), toolResult("a", strings.Repeat("가", 1<<20)), toolResult("b", strings.Repeat("b", 1<<20)))
	mustContext(t, s)
	if tokens := s.conversation.tokens(); tokens > s.limits.usableTokens/2 {
		t.Fatalf("%d tokens", tokens)
	}
}

func TestForkSharesHistoryWithoutCopying(t *testing.T) {
	t.Parallel()
	s := mustCreate(t, largeOptions())
	mustAppend(t, s, userText(strings.Repeat("history ", 100_000)), assistantCalls("I will delegate", "subagent"))
	child, err := s.Fork(s.options)
	mustNot(t, err)
	defer child.Close()
	mustAppend(t, s, toolResult("subagent", "parent only"))
	mustAppend(t, child, userText("child only"))
	info, err := os.Stat(child.Path())
	mustNot(t, err)
	got := allText(mustContext(t, child).Messages)
	if info.Size() > 1000 || !strings.Contains(got, "history") || !strings.Contains(got, "child only") {
		t.Fatalf("the fork takes %d bytes", info.Size())
	}
	if strings.Contains(got, "delegate") || strings.Contains(got, "parent only") {
		t.Fatal("the fork sees the unfinished step of its parent")
	}
}

func TestRecentListsLastUsedFirst(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	older, err := Create(root, "/older", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	newer, err := Create(root, "/newer", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustAppend(t, newer, userText("newer question"))
	mustAppend(t, older, userText("older question"))
	mustNot(t, errors.Join(older.Close(), newer.Close()))
	mustNot(t, os.Chtimes(older.Path(), time.Time{}, time.Now().Add(time.Hour)))
	mustNot(t, os.Mkdir(root+"/broken", 0o700))
	got, err := Recent(root, 1)
	mustNot(t, err)
	if len(got) != 1 || got[0].Directory != "/older" || got[0].FirstMessage != "older question" {
		t.Fatalf("got %+v", got)
	}
}
