package loop

import (
	"context"
	"encoding/json/jsontext"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer func(context.Context, Request) (Reply, error)

type scriptedModel struct {
	mutex    sync.Mutex
	answers  []answer
	requests []Request
}

func (*scriptedModel) ContextTokens() int { return 100_000 }
func (*scriptedModel) OutputTokens() int  { return 10_000 }
func (*scriptedModel) Efforts() []Effort  { return nil }
func (*scriptedModel) ReadsImages() bool  { return false }

func (m *scriptedModel) Reply(ctx context.Context, request Request) (Reply, error) {
	m.mutex.Lock()
	next := m.answers[min(len(m.requests), len(m.answers)-1)]
	m.requests = append(m.requests, request)
	m.mutex.Unlock()
	return next(ctx, request)
}

func say(text string) answer {
	return func(context.Context, Request) (Reply, error) {
		return {Message: {Model: "model", Text: text}}, nil
	}
}

func call(calls ...session.ToolCall) answer {
	return func(context.Context, Request) (Reply, error) {
		return {Message: {Model: "model", ToolCalls: calls}}, nil
	}
}

func fail(err error) answer {
	return func(context.Context, Request) (Reply, error) { return {}, err }
}

type testFailure struct {
	isRetryable bool
	isTooLong   bool
	delay       time.Duration
}

func (testFailure) Error() string               { return "test failure" }
func (f testFailure) Retryable() bool           { return f.isRetryable }
func (f testFailure) RetryDelay() time.Duration { return f.delay }
func (f testFailure) ContextTooLong() bool      { return f.isTooLong }

type testTool struct {
	name       string
	isParallel bool
	run        func(context.Context, jsontext.Value) (string, error)
}

func (t testTool) Name() string               { return t.name }
func (t testTool) Description() string        { return t.name }
func (t testTool) Parameters() jsontext.Value { return jsontext.Value(`{"type":"object"}`) }
func (t testTool) Parallel() bool             { return t.isParallel }

func (t testTool) Run(ctx context.Context, arguments jsontext.Value) (string, error) {
	return t.run(ctx, arguments)
}

type recorder struct {
	mutex  sync.Mutex
	events []Event
}

func (r *recorder) show(event Event) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.events = append(r.events, event)
}

func eventsOf[E Event](r *recorder) []E {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	wanted := slices.DeleteFunc(slices.Clone(r.events), func(event Event) bool { _, isWanted := event.(E); return !isWanted })
	found := make([]E, len(wanted))
	for index, event := range wanted {
		found[index] = event.(E)
	}
	return found
}

func startAgent(t *testing.T, model *scriptedModel, tools ...Tool) (*Agent, *recorder) {
	t.Helper()
	summarize := func(context.Context, session.SummaryRequest) (string, error) { return "summary", nil }
	options := session.Options{ContextTokens: 100_000, OutputTokens: 10_000, Summarize: summarize}
	opened, err := session.Create(t.TempDir(), "/work", {System: "system", Tools: Definitions(tools)}, options)
	if err != nil {
		t.Fatal(err)
	}
	recorded := &recorder{}
	agent := New({Session: opened, SessionID: "test", Model: model, Tools: tools, Reminder: func() string { return "" }, Show: recorded.show})
	t.Cleanup(func() {
		agent.Close()
		opened.Close()
	})
	return agent, recorded
}

func ask(t *testing.T, agent *Agent, text string) {
	t.Helper()
	agent.Send({Text: text})
	if err := agent.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func lastMessages(model *scriptedModel) []session.Message {
	model.mutex.Lock()
	defer model.mutex.Unlock()
	return model.requests[len(model.requests)-1].Context.Messages
}
