package loop

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestSteeringIsAlwaysAnswered(t *testing.T) {
	works := testTool{name: "work", run: func(context.Context, jsontext.Value) (string, error) { return "done", nil }}
	for range 300 {
		agent, recorded := startAgent(t, &scriptedModel{answers: []answer{workUntilSteered}}, works)
		agent.Send({Text: "go"})
		for len(eventsOf[ToolFinished](recorded)) == 0 {
		}
		agent.Steer({Text: "steer"})
		agent.Wait(t.Context())
		wantLastAnswer(t, eventsOf[TurnFinished](recorded), "steered")
	}
}

func wantLastAnswer(t *testing.T, turns []TurnFinished, want string) {
	t.Helper()
	if last := turns[len(turns)-1]; last.Answer != want || last.Err != nil {
		t.Fatalf("got %+v", turns)
	}
}

func workUntilSteered(ctx context.Context, request Request) (Reply, error) {
	messages := request.Context.Messages
	last, _ := messages[len(messages)-1].(session.UserMessage)
	if len(last.Content) > 0 && last.Content[0].Text == "steer" {
		return {Message: {Text: "steered"}}, ctx.Err()
	}
	return {Message: {ToolCalls: {{ID: session.ToolCallID(fmt.Sprint(len(messages))), Name: "work", Arguments: "{}"}}}}, nil
}

func TestUnansweredMessagesDoNotShutOutNewOnes(t *testing.T) {
	model := &scriptedModel{answers: []answer{fail(testFailure{}), fail(testFailure{}), fail(testFailure{}), say("back")}}
	agent, recorded := startAgent(t, model)
	for range 3 {
		ask(t, agent, strings.Repeat("x", 44_000))
	}
	ask(t, agent, strings.Repeat("y", 10_000))
	wantLastAnswer(t, eventsOf[TurnFinished](recorded), "back")
}
