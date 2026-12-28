package ollama

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const limited = `{"error":"you have reached your weekly usage limit"}`

func TestReplyIsComplete(t *testing.T) {
	stream := `data: {"choices":[{"delta":{"reasoning":"hm"}}]}

data: {"choices":[{"delta":{"content":"ok","tool_calls":[{"index":0,"id":"c","function":{"name":"bash","arguments":"{}"}}]}}]}

data: {"choices":[{"delta":{},"finish_reason":"length"}]}

data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":2,"prompt_tokens_details":{"cached_tokens":8}}}

`
	model := openModel(t, respond(200, stream), nil)
	var shown []loop.Delta
	got, err := model.Reply(t.Context(), requestShowing(func(delta loop.Delta) { shown = append(shown, delta) }))
	calls := []session.ToolCall{{ID: "c", Name: "bash", Arguments: "{}"}}
	want := loop.Reply{
		Message:  {Model: "deep", Text: "ok", Reasoning: "hm", ToolCalls: calls, ContextTokens: 12},
		Usage:    {InputTokens: 10, CachedTokens: 8, OutputTokens: 2},
		CutShort: true,
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%v\n got %+v\nwant %+v", err, got, want)
	}
	if !reflect.DeepEqual(shown, []loop.Delta{{Reasoning: "hm"}, {Text: "ok"}}) {
		t.Fatalf("%+v", shown)
	}
}

func TestLimitedAccountIsLeftForTheNextOne(t *testing.T) {
	var asked atomic.Int32
	first := func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		respond(429, limited)(w, r)
	}
	model := openModel(t, first, say("second"))
	for range 3 {
		requireSecond(t, model)
	}
	if asked.Load() != 1 {
		t.Fatalf("the limited account was asked %d times", asked.Load())
	}
}

func TestLimitInMidStreamRestarts(t *testing.T) {
	brokenOff := `data: {"choices":[{"delta":{"content":"half"}}]}

data: {"error":{"message":"rate limit"}}

`
	model := openModel(t, respond(200, brokenOff), say("whole"))
	var shown []loop.Delta
	reply, err := model.Reply(t.Context(), requestShowing(func(delta loop.Delta) { shown = append(shown, delta) }))
	if err != nil || reply.Message.Text != "whole" {
		t.Fatal(reply, err)
	}
	if !reflect.DeepEqual(shown, []loop.Delta{{Text: "half"}, {Restarted: true}, {Text: "whole"}}) {
		t.Fatalf("%+v", shown)
	}
}

func TestEveryAccountFailing(t *testing.T) {
	model := openModel(t, respond(402, `{"error":"no credit"}`), respond(429, `{"error":"slow down"}`))
	_, err := model.Reply(t.Context(), requestShowing(ignore))
	failure, ok := errors.AsType[loop.Failure](err)
	if !ok || !failure.Retryable() {
		t.Fatal(err)
	}
	if want := "main: quota_exhausted: no credit\nsecond: rate_limited: slow down"; err.Error() != want {
		t.Fatalf("got %s", err)
	}
}

func TestServerFailureDoesNotRotate(t *testing.T) {
	model := openModel(t, respond(500, `{"error":"broken"}`), say("second"))
	_, err := model.Reply(t.Context(), requestShowing(ignore))
	if failure, ok := errors.AsType[*protocol.Error](err); !ok || failure.Kind != protocol.ErrorKindServer {
		t.Fatal(err)
	}
}

func TestCancelKeepsOnlyWhatWasSaid(t *testing.T) {
	first := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `data: {"choices":[{"delta":{"content":"half","tool_calls":[{"index":0,"id":"c"}]}}]}`+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
	model := openModel(t, first, say("second"))
	ctx, cancel := context.WithCancel(t.Context())
	reply, err := model.Reply(ctx, requestShowing(func(loop.Delta) { cancel() }))
	want := loop.Reply{Message: {Model: "deep", Text: "half"}}
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(reply, want) {
		t.Fatalf("%v %+v", err, reply)
	}
}

func TestManySessionsShareOneModel(t *testing.T) {
	model := openModel(t, respond(429, limited), say("second"))
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() { requireSecond(t, model) })
	}
	group.Wait()
}

func requireSecond(t *testing.T, model *Model) {
	reply, err := model.Reply(t.Context(), requestShowing(ignore))
	if err != nil || reply.Message.Text != "second" {
		t.Error(reply, err)
	}
}

func TestBlockDuration(t *testing.T) {
	cases := map[protocol.Error]time.Duration{
		{Kind: protocol.ErrorKindRateLimited}:                                  time.Second,
		{Kind: protocol.ErrorKindRateLimited, RetryAfter: time.Minute}:         time.Minute,
		{Kind: protocol.ErrorKindQuotaExhausted, RetryAfter: time.Minute}:      5 * time.Minute,
		{Kind: protocol.ErrorKindQuotaExhausted, RetryAfter: 1000 * time.Hour}: 1000 * time.Hour,
	}
	for failure, want := range cases {
		requireDuration(t, blockDuration(&failure), want)
	}
}

func requireDuration(t *testing.T, got, want time.Duration) {
	t.Helper()
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
