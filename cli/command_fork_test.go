package main

import (
	"context"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent"
	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type fakeProvider struct{}

func (fakeProvider) Models(context.Context) ([]session.ModelID, error) { return {"fake"}, nil }
func (fakeProvider) Model(context.Context, loop.ModelChoice) (loop.Model, error) {
	return fakeModel{}, nil
}
func (fakeProvider) Usage(context.Context) []loop.AccountUsage { return nil }

type fakeModel struct{}

func (fakeModel) ContextTokens() int     { return 100_000 }
func (fakeModel) OutputTokens() int      { return 10_000 }
func (fakeModel) Efforts() []loop.Effort { return nil }
func (fakeModel) ReadsImages() bool      { return false }

func (fakeModel) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	text := ""
	for _, message := range request.Context.Messages {
		text += textIn(contentOf(message))
	}
	switch {
	case strings.Contains(text, "hang"):
		<-ctx.Done()
		return {}, ctx.Err()
	case strings.Contains(text, "job-output"):
		return {Message: {Model: "fake", Text: "all done"}}, nil
	case strings.Contains(text, "started background job"):
		return {Message: {Model: "fake", Text: "waiting"}}, nil
	}
	call := session.ToolCall{ID: "1", Name: "bash", Arguments: `{"command":"sleep 0.1; echo job-output","run_in_background":true}`}
	return {Message: {Model: "fake", ToolCalls: {call}}}, nil
}

func contentOf(message session.Message) session.UserMessage {
	result, isResult := message.(session.ToolResult)
	if isResult {
		return {Content: result.Content}
	}
	input, _ := message.(session.UserMessage)
	return input
}

func startLead(t *testing.T, c *chat) *agent.Agent {
	t.Helper()
	c.launch.options.Providers = map[loop.ProviderName]loop.Provider{"test": fakeProvider{}}
	c.launch.options.Route = {Provider: "test", Model: "fake"}
	c.launch.options.Show = func(agent.Name, loop.Event) {}
	lead, err := agent.Start(t.Context(), c.launch.options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lead.Close() })
	return lead
}

func TestAForkWorksUntilItsJobsEnd(t *testing.T) {
	c := chatIn(t)
	c.lead = startLead(t, c)
	name := ""
	c.update(func() {
		c.forkSession("start")
		name = c.forks[0].shortName()
	})
	want(t, len(name), 12)
	c.forking.Wait()
	want(t, len(c.forks), 0)
	shown := visible(c.feed.takeNew(80, false))
	want(t, shown, "  Forked session "+name+" is running: start\n  Forked session "+name+" finished: all done")
}

func TestForksCanBeListedAndCanceled(t *testing.T) {
	c := chatIn(t)
	c.lead = startLead(t, c)
	c.update(func() { c.forkSession("hang") })
	c.update(func() { c.showForks("") })
	c.update(func() { c.showForks("cancel nobody") })
	c.update(func() { c.showForks("cancel " + c.forks[0].shortName()) })
	c.forking.Wait()
	c.showForks("")
	shown := visible(c.feed.takeNew(80, false))
	for _, wanted := range []string{"running 0s — hang", "no running fork named nobody", "Canceling forked session", "No forked sessions are running."} {
		want(t, strings.Contains(shown, wanted), true)
	}
}
