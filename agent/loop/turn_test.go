package loop

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestToolResultsReachTheModel(t *testing.T) {
	echo := testTool{name: "echo", run: func(_ context.Context, arguments jsontext.Value) (string, error) { return string(arguments), nil }}
	model := &scriptedModel{answers: []answer{call({ID: "1", Name: "echo", Arguments: `{"a":1}`}, {ID: "2", Name: "missing", Arguments: `{}`}), say("done")}}
	agent, recorded := startAgent(t, model, echo)
	ask(t, agent, "go")
	messages := lastMessages(model)
	if len(messages) != 4 || resultText(messages[2]) != `{"a":1}` || resultText(messages[3]) != `Error: there is no tool named "missing"` {
		t.Fatalf("got %+v", messages)
	}
	if turns := eventsOf[TurnFinished](recorded); len(turns) != 1 || turns[0] != (TurnFinished{Answer: "done"}) {
		t.Fatalf("got %+v", turns)
	}
}

func resultText(message session.Message) string {
	return message.(session.ToolResult).Content[0].Text
}

func TestInputDuringAToolReachesTheNextStep(t *testing.T) {
	var agent *Agent
	busy := testTool{name: "busy", run: func(context.Context, jsontext.Value) (string, error) {
		agent.Send({Text: "also this"})
		agent.Notify("a job finished")
		return "ok", nil
	}}
	model := &scriptedModel{answers: []answer{call({ID: "1", Name: "busy", Arguments: `{}`}), say("done")}}
	agent, recorded := startAgent(t, model, busy)
	ask(t, agent, "go")
	if got := len(lastMessages(model)); got != 5 {
		t.Fatalf("the model saw %d messages", got)
	}
	if got := len(eventsOf[TurnFinished](recorded)); got != 1 {
		t.Fatalf("%d turns", got)
	}
}

func TestNoticeWakesAnIdleAgent(t *testing.T) {
	model := &scriptedModel{answers: []answer{say("one"), say("two")}}
	agent, recorded := startAgent(t, model)
	ask(t, agent, "go")
	agent.Notify("a job finished")
	agent.Wait(t.Context())
	if turns := eventsOf[TurnFinished](recorded); len(turns) != 2 || turns[1].Answer != "two" {
		t.Fatalf("got %+v", turns)
	}
}

func TestParallelToolsOverlapAndOthersDoNot(t *testing.T) {
	wait := func(context.Context, jsontext.Value) (string, error) { time.Sleep(time.Second); return "ok", nil }
	read, bash := session.ToolCall{Name: "read", Arguments: `{}`}, session.ToolCall{Name: "bash", Arguments: `{}`}
	model := &scriptedModel{answers: []answer{call(read, read, read, bash, bash, read), say("done")}}
	took, _ := timeToAnswer(t, model, testTool{name: "read", isParallel: true, run: wait}, testTool{name: "bash", run: wait})
	if took != 4*time.Second {
		t.Fatalf("took %s", took)
	}
}

func TestInterruptKeepsWhatWasSaid(t *testing.T) {
	started := make(chan struct{})
	talk := func(ctx context.Context, request Request) (Reply, error) {
		request.Show({Text: "half an ans"})
		close(started)
		<-ctx.Done()
		return {Message: {Model: "model", Text: "half an ans"}}, ctx.Err()
	}
	model := &scriptedModel{answers: []answer{talk, say("fine")}}
	agent, recorded := startAgent(t, model)
	agent.Send({Text: "go"})
	<-started
	agent.Interrupt()
	agent.Wait(t.Context())
	if turns := eventsOf[TurnFinished](recorded); !errors.Is(turns[0].Err, context.Canceled) {
		t.Fatalf("got %+v", turns)
	}
	ask(t, agent, "continue")
	if said := lastMessages(model)[1].(session.AssistantMessage).Text; said != "half an ans" {
		t.Fatalf("got %q", said)
	}
}

func TestInterruptStopsToolsAndTheSessionGoesOn(t *testing.T) {
	started := make(chan struct{})
	block := testTool{name: "block", run: func(ctx context.Context, _ jsontext.Value) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}}
	model := &scriptedModel{answers: []answer{call({ID: "1", Name: "block", Arguments: `{}`}, {ID: "2", Name: "block", Arguments: `{}`}), say("fine")}}
	agent, _ := startAgent(t, model, block)
	agent.Send({Text: "go"})
	<-started
	agent.Interrupt()
	agent.Wait(t.Context())
	ask(t, agent, "continue")
	messages := lastMessages(model)
	if len(messages) != 5 || !strings.Contains(resultText(messages[3]), "interrupted") {
		t.Fatalf("got %+v", messages)
	}
}

func TestInterruptReadsQueuedMessageImmediately(t *testing.T) {
	started := make(chan struct{})
	block := testTool{name: "block", run: func(ctx context.Context, _ jsontext.Value) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}}
	model := &scriptedModel{answers: []answer{
		call({ID: "1", Name: "block", Arguments: `{}`}),
		say("steered answer"),
	}}
	agent, recorded := startAgent(t, model, block)
	agent.Send({Text: "first"})
	<-started
	agent.Send({Text: "steered message"})
	agent.Interrupt()
	agent.Wait(t.Context())
	turns := eventsOf[TurnFinished](recorded)
	if len(turns) != 2 || !errors.Is(turns[0].Err, context.Canceled) || turns[1].Answer != "steered answer" {
		t.Fatalf("got %+v", turns)
	}
	if !strings.Contains(fmt.Sprint(lastMessages(model)), "steered message") {
		t.Fatal("the queued message was not read after the interrupt")
	}
}

func TestCloseStopsARunningTurn(t *testing.T) {
	hang := func(ctx context.Context, _ Request) (Reply, error) { <-ctx.Done(); return {}, ctx.Err() }
	agent, _ := startAgent(t, &scriptedModel{answers: []answer{hang}})
	agent.Send({Text: "go"})
	agent.Close()
	agent.Send({Text: "ignored"})
	if agent.IsRunning() {
		t.Fatal("still running")
	}
}

func TestMessageTooLargeIsReportedAndDropped(t *testing.T) {
	model := &scriptedModel{answers: []answer{say("fine")}}
	agent, recorded := startAgent(t, model)
	ask(t, agent, strings.Repeat("long ", 200_000))
	ask(t, agent, "short")
	turns := eventsOf[TurnFinished](recorded)
	if !errors.Is(turns[0].Err, session.ErrMessageTooLarge) || turns[1].Err != nil {
		t.Fatalf("got %+v", turns)
	}
}

func TestInterruptRightAfterSendStopsTheTurn(t *testing.T) {
	waits := func(ctx context.Context, _ Request) (Reply, error) {
		<-ctx.Done()
		return {}, ctx.Err()
	}
	for range 200 {
		agent, recorded := startAgent(t, &scriptedModel{answers: []answer{waits}})
		agent.Send({Text: "go"})
		agent.Interrupt()
		agent.Wait(t.Context())
		wantOneCanceledTurn(t, eventsOf[TurnFinished](recorded))
	}
}

func wantOneCanceledTurn(t *testing.T, turns []TurnFinished) {
	t.Helper()
	if len(turns) != 1 || !errors.Is(turns[0].Err, context.Canceled) {
		t.Fatalf("got %+v", turns)
	}
}
