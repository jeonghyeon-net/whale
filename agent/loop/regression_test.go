package loop

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestCanceledToolCallIsNotRun(t *testing.T) {
	ran := false
	echo := testTool{name: "echo", run: func(context.Context, jsontext.Value) (string, error) {
		ran = true
		return "ran", nil
	}}
	agent, _ := startAgent(t, &scriptedModel{answers: []answer{say("done")}}, echo)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, err := agent.use(ctx, session.ToolCall{ID: "1", Name: "echo", Arguments: `{}`})
	if !errors.Is(err, context.Canceled) || ran {
		t.Fatalf("got %v, ran %v", err, ran)
	}
}

func TestNewWithoutCallbacksDoesNotPanic(t *testing.T) {
	opened, err := session.Create(t.TempDir(), "/work", session.Setup{System: "system"}, session.Options{
		ContextTokens: 100_000, OutputTokens: 10_000,
		Summarize: func(context.Context, session.SummaryRequest) (string, error) { return "summary", nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	model := &scriptedModel{answers: []answer{say("done")}}
	agent := New(Options{Session: opened, SessionID: "test", Model: model})
	agent.Send({Text: "go"})
	if err := agent.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	agent.Close()
}

func TestAlreadyFittedArgumentsKeepTheOriginalSlice(t *testing.T) {
	schema := jsontext.Value(`{"type":"object","properties":{"count":{"type":"integer"},"all":{"type":"boolean"}}}`)
	given := jsontext.Value(`{"count":2,"all":true,"unknown":"3"}`)
	got := fitArguments(given, schema)
	if len(got) != len(given) || &got[0] != &given[0] {
		t.Fatalf("allocated a new value: %s", got)
	}
	if got := string(fitArguments([]byte(`{"count":"2"}`), []byte(`{"type":"object"}`))); got != `{"count":"2"}` {
		t.Fatalf("got %s", got)
	}
}

func TestUnchangedCallsKeepTheOriginalSlice(t *testing.T) {
	good := session.AssistantMessage{
		ProviderData: jsontext.Value(`{}`),
		ToolCalls: []session.ToolCall{
			{ID: "1", Name: "mcp__a-b", Arguments: ` {"a": 1} `},
			{ID: "2", Name: "bash", Arguments: `{}`},
		},
	}
	usable := withUsableCalls(good)
	if &usable.ToolCalls[0] != &good.ToolCalls[0] || usable.ProviderData == nil {
		t.Fatalf("copied unchanged calls: %+v", usable)
	}
}

func TestManyDuplicateCallsGetUniqueIDs(t *testing.T) {
	calls := make([]session.ToolCall, 100)
	for index := range calls {
		calls[index] = session.ToolCall{ID: "same", Name: "bash", Arguments: `{}`}
	}
	usable := withUsableCalls(session.AssistantMessage{ToolCalls: calls})
	ids := make(map[session.ToolCallID]struct{}, len(calls))
	for _, call := range usable.ToolCalls {
		if _, duplicate := ids[call.ID]; duplicate || call.ID == "" {
			t.Fatalf("duplicate id %q", call.ID)
		}
		ids[call.ID] = struct{}{}
	}
}

func TestIsRunningDoesNotWaitForModelChange(t *testing.T) {
	model := &scriptedModel{answers: []answer{say("done")}}
	agent, _ := startAgent(t, model)
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseNow := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseNow()
	done := make(chan error, 1)
	go func() {
		done <- agent.ChangeModel(func() (Model, []Tool, error) {
			close(started)
			<-release
			return model, nil, nil
		})
	}()
	<-started

	running := make(chan bool, 1)
	go func() { running <- agent.IsRunning() }()
	select {
	case got := <-running:
		if got {
			t.Fatal("reported running while waiting for a model change")
		}
	case <-time.After(time.Second):
		releaseNow()
		<-done
		t.Fatal("IsRunning blocked during a model change callback")
	}
	releaseNow()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("model change did not finish")
	}
}

func TestSendWaitsForModelChange(t *testing.T) {
	model := &scriptedModel{answers: []answer{say("done")}}
	agent, _ := startAgent(t, model)
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseNow := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseNow()
	changeDone := make(chan error, 1)
	go func() {
		changeDone <- agent.ChangeModel(func() (Model, []Tool, error) {
			close(started)
			<-release
			return model, nil, nil
		})
	}()
	<-started

	sent := make(chan struct{})
	go func() {
		agent.Send({Text: "go"})
		close(sent)
	}()
	select {
	case <-sent:
		t.Fatal("Send finished during a model change")
	case <-time.After(20 * time.Millisecond):
	}
	releaseNow()
	select {
	case <-sent:
	case <-time.After(2 * time.Second):
		t.Fatal("Send did not finish after the model change")
	}
	select {
	case err := <-changeDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("model change did not finish")
	}
	if err := agent.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
}
