package opencode

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestLimitedAccountHandsOverAndTheNextStays(t *testing.T) {
	refusals := []http.HandlerFunc{
		refuse(429, "GoUsageLimitError", "Go usage limit exceeded"),
		refuse(429, "FreeUsageLimitError", "Free usage limit reached."),
		refuse(429, "BudgetLimitError", "A budget policy for this model has been reached."),
		refuse(402, "server_error", "Upstream request failed: Insufficient account funds"),
		refuse(403, "EntitlementError", "OpenCode Go subscription required."),
		refuse(401, "authentication_error", "Invalid credential"),
	}
	for _, refusal := range refusals {
		requireHandOver(t, refusal)
	}
}

func requireHandOver(t *testing.T, refusal http.HandlerFunc) {
	t.Helper()
	asked := 0
	first := func(w http.ResponseWriter, r *http.Request) {
		asked++
		refusal(w, r)
	}
	model := mustModel(t, open(t, answers{"a": first, "b": say(chatText("b"))}, "a", "b"), "glm")
	for range 2 {
		reply, err := model.Reply(t.Context(), ask(user("hi")))
		mustNot(t, err)
		mustEqual(t, reply.Message.Text, "b")
	}
	mustEqual(t, asked, 1)
}

func TestEveryAccountLimited(t *testing.T) {
	slow := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		refuse(429, "rate_limit_error", "slow down")(w, r)
	}
	model := mustModel(t, open(t, answers{"a": refuse(402, "CreditLimitExceeded", "none"), "b": slow}, "a", "b"), "gpt")
	_, err := model.Reply(t.Context(), ask(user("hi")))
	failure, isFailure := errors.AsType[loop.Failure](err)
	if !isFailure || !failure.Retryable() || failure.RetryDelay() != 7*time.Second {
		t.Fatal(err)
	}
	if !strings.Contains(err.Error(), "a: ") || !strings.Contains(err.Error(), "b: ") {
		t.Fatal(err)
	}
}

func TestLimitInMidStreamRestartsTheScreen(t *testing.T) {
	broken := say("data: {\"choices\":[{\"delta\":{\"content\":\"half\"}}]}\n\n" +
		"data: {\"error\":{\"type\":\"GoUsageLimitError\",\"message\":\"Go usage limit exceeded\"}}\n\n")
	model := mustModel(t, open(t, answers{"a": broken, "b": say(chatText("whole"))}, "a", "b"), "glm")
	var screen screen
	request := ask(user("hi"))
	request.Show = screen.show
	reply, err := model.Reply(t.Context(), request)
	mustNot(t, err)
	mustEqual(t, reply.Message.Text, "whole")
	mustEqual(t, screen.text, "half|whole")
}

func TestOtherFailuresDoNotRotate(t *testing.T) {
	unreachable := func(http.ResponseWriter, *http.Request) { t.Error("the second account was asked") }
	for _, status := range []int{400, 404, 500, 503} {
		model := mustModel(t, open(t, answers{"a": refuse(status, "server_error", "no"), "b": unreachable}, "a", "b"), "glm")
		_, err := model.Reply(t.Context(), ask(user("hi")))
		requireChatError(t, err, status)
	}
}

func requireChatError(t *testing.T, err error, status int) {
	t.Helper()
	failure, isDirect := err.(*chat.Error)
	if !isDirect || failure.StatusCode != status {
		t.Errorf("%d: %v", status, err)
	}
}

func TestCancelInMidStreamKeepsOnlyText(t *testing.T) {
	for id, body := range map[session.ModelID]string{
		"glm": `data: {"choices":[{"delta":{"content":"half","tool_calls":[{"id":"c","function":{"name":"bash"}}]}}]}`,
		"gpt": `data: {"type":"response.output_text.delta","delta":"half"}`,
	} {
		requirePartialReply(t, id, body)
	}
}

func requirePartialReply(t *testing.T, id session.ModelID, body string) {
	t.Helper()
	hang := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
	model := mustModel(t, open(t, answers{"a": hang, "b": hang}, "a", "b"), id)
	ctx, cancel := context.WithCancel(t.Context())
	request := ask(user("hi"))
	request.Show = func(loop.Delta) { cancel() }
	reply, err := model.Reply(ctx, request)
	if !errors.Is(err, ctx.Err()) || err.(loop.Failure).Retryable() {
		t.Fatal(err)
	}
	mustEqual(t, reply.Message.Text, "half")
	if reply.Message.ToolCalls != nil || reply.Message.ProviderData != nil {
		t.Fatalf("%+v", reply.Message)
	}
}

func TestManySessionsShareOneModel(t *testing.T) {
	limited := refuse(429, "GoUsageLimitError", "Go usage limit exceeded")
	model := mustModel(t, open(t, answers{"a": limited, "b": say(chatText("b"))}, "a", "b"), "glm")
	var waiting sync.WaitGroup
	for range 50 {
		waiting.Go(func() { requireText(t, model, "b") })
	}
	waiting.Wait()
}

func requireText(t *testing.T, model *Model, want string) {
	reply, err := model.Reply(t.Context(), ask(user("hi")))
	if err != nil || reply.Message.Text != want {
		t.Error(reply, err)
	}
}

func TestSuccessForgetsEarlierFailures(t *testing.T) {
	answers := answers{"a": refuse(429, "rate_limit_error", "slow down")}
	model := mustModel(t, open(t, answers, "a"), "glm")
	_, err := model.Reply(t.Context(), ask(user("hi")))
	if err == nil {
		t.Fatal("want an error")
	}
	answers["a"] = say(chatText("a"))
	requireText(t, model, "a")
	mustEqual(t, model.provider.waitGuesses.guesses[0], waitGuess{})
}
