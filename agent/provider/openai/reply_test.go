package openai

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestReplyIsComplete(t *testing.T) {
	model := startFake(t).openModel(t, keyAccount("a"))
	reply := mustReply(t, model, ask(userSays("hi")))
	if reply.Message.Text != "hello" || reply.Message.ContextTokens != 15 || reply.Message.Model != "gpt-6" {
		t.Fatalf("%+v", reply)
	}
	if reply.Usage != (loop.Usage{InputTokens: 10, CachedTokens: 4, OutputTokens: 5}) || reply.CutShort {
		t.Fatalf("%+v", reply)
	}
}

func TestLimitedAccountIsReplacedAndStaysReplaced(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	fake.answers["access-0"] = []string{limitFailure}
	mustReply(t, model, ask(userSays("hi")))
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "access-0", "sk-b", "sk-b")
}

func TestLimitInMidStreamRestartsTheScreen(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	fake.answers["access-0"] = []string{limitInside}
	var shown []string
	request := ask(userSays("hi"))
	request.Show = func(delta loop.Delta) { shown = append(shown, fmt.Sprintf("%s%v", delta.Text, delta.Restarted)) }
	if reply := mustReply(t, model, request); reply.Message.Text != "hello" {
		t.Fatal(reply.Message.Text)
	}
	wantLines(t, shown, "halffalse", "true", "hellofalse")
}

func TestEveryLimitedAccountIsReportedAndTriedAgain(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Hour), keyAccount("b"))
	fake.answers["access-0"] = []string{limitFailure}
	fake.answers["sk-b"] = []string{`429 {"error":{"message":"slow down"}}`}
	_, err := model.Reply(t.Context(), ask(userSays("hi")))
	wantError(t, err, "plus: quota_exhausted: Usage limit reached. (see https://chatgpt.com/settings/usage)\nb: rate_limited")
	if failure, ok := errors.AsType[loop.Failure](err); !ok || !failure.Retryable() {
		t.Fatal(err)
	}
	mustReply(t, model, ask(userSays("hi")))
	fake.wantTokens(t, "access-0", "sk-b", "access-0")
}

func TestRotationFollowsTheKindOfFailure(t *testing.T) {
	fake := startFake(t)
	rotating := []string{
		`403 {"error":{"code":"subscription_sharing_user_not_eligible","message":"no"}}`,
		`403 {"detail":"region"}`,
		`429 {"error":{"code":"subscription_sharing_workplace_individual_usage_limit_exceeded","message":"no"}}`,
		`429 {"error":{"code":"insufficient_quota","message":"no"}}`,
	}
	for _, failure := range rotating {
		model := fake.openModel(t, keyAccount("a"), keyAccount("b"))
		fake.answers["sk-a"] = []string{failure}
		mustReply(t, model, ask(userSays("hi")))
	}
	final := []string{
		`503 {"error":{"code":"subscription_sharing_usage_unavailable","message":"no"}}`,
		`400 {"error":{"code":"context_length_exceeded","message":"too long"}}`,
	}
	for _, failure := range final {
		model := fake.openModel(t, keyAccount("a"), keyAccount("b"))
		fake.answers["sk-a"] = []string{failure}
		_, err := model.Reply(t.Context(), ask(userSays("hi")))
		wantError(t, err, "o")
		fake.wantTokens(t, "sk-a")
	}
}

func TestCancelKeepsOnlyTheTextSoFar(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, keyAccount("a"), keyAccount("b"))
	fake.answers["sk-a"] = []string{halfAnswer}
	ctx, cancel := context.WithCancel(t.Context())
	request := ask(userSays("hi"))
	request.Show = func(loop.Delta) { cancel() }
	reply, err := model.Reply(ctx, request)
	if !errors.Is(err, context.Canceled) || reply.Message.Text != "half" || reply.Message.ProviderData != nil {
		t.Fatalf("%v %+v", err, reply)
	}
	fake.wantTokens(t, "sk-a")
}

func TestCutShortAnswerHasNoToolCalls(t *testing.T) {
	for _, reason := range []string{"max_output_tokens", "content_filter"} {
		fake := startFake(t)
		model := fake.openModel(t, keyAccount("a"))
		fake.answers["sk-a"] = []string{strings.Replace(callAnswer, `{"status":"completed"}}`,
			`{"status":"incomplete","incomplete_details":{"reason":"`+reason+`"}}}`, 1)}
		reply := mustReply(t, model, ask(userSays("hi")))
		if !reply.CutShort || reply.Message.ToolCalls != nil || reply.Message.ProviderData != nil {
			t.Fatalf("%s: %+v", reason, reply)
		}
	}
}

func TestManySessionsShareOneModel(t *testing.T) {
	fake := startFake(t)
	model := fake.openModel(t, planAccount("plus", time.Minute), keyAccount("b"))
	fake.answers["access-1"] = slices.Repeat([]string{limitFailure}, 5)
	var sessions sync.WaitGroup
	for range 50 {
		sessions.Go(func() { replyOrReport(t, model) })
	}
	sessions.Wait()
	fake.wantRefreshes(t, 1)
}

func replyOrReport(t *testing.T, model *Model) {
	if _, err := model.Reply(t.Context(), ask(userSays("hi"))); err != nil {
		t.Error(err)
	}
}
