package loop

import (
	"context"
	"encoding/json/jsontext"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestUnreadMessagesCanBeTakenBack(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	slow := testTool{name: "slow", run: func(context.Context, jsontext.Value) (string, error) {
		close(started)
		<-finish
		return "ok", nil
	}}
	model := &scriptedModel{answers: []answer{call({ID: "1", Name: "slow", Arguments: "{}"}), say("done")}}
	agent, _ := startAgent(t, model, slow)
	agent.Send({Text: "first"})
	<-started
	agent.Send({Text: "wait, no"})
	agent.Notify("a job ended")
	if !agent.TakeBack() || agent.TakeBack() {
		t.Fatal("the message was not taken back exactly once")
	}
	close(finish)
	if err := agent.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	messages := lastMessages(model)
	last := messages[len(messages)-1].(session.UserMessage)
	if got := last.Content[0].Text; len(messages) != 4 || got != "a job ended" {
		t.Fatal(len(messages), got)
	}
}
