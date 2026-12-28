package agent

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type answer func(ctx context.Context, request loop.Request) (loop.Reply, error)

type rule struct {
	lastMessageHas string
	answer         answer
}

type fakeModel []rule

func (fakeModel) ContextTokens() int { return 200_000 }
func (fakeModel) OutputTokens() int  { return 20_000 }

func (m fakeModel) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	last := lastText(request)
	matching := slices.IndexFunc(m, func(one rule) bool { return strings.Contains(last, one.lastMessageHas) })
	return m[matching].answer(ctx, request)
}

func use(name session.ToolName, arguments string) answer {
	return func(context.Context, loop.Request) (loop.Reply, error) {
		call := session.ToolCall{ID: session.ToolCallID(uuid.New().String()), Name: name, Arguments: session.EncodedJSON(arguments)}
		return {Message: {Model: "fake", ToolCalls: {call}}}, nil
	}
}

func say(text string) answer {
	return sayAbout(func(loop.Request) string { return text })
}

func sayAbout(describe func(loop.Request) string) answer {
	return func(_ context.Context, request loop.Request) (loop.Reply, error) {
		return {Message: {Model: "fake", Text: describe(request)}}, nil
	}
}

func hang(ctx context.Context, _ loop.Request) (loop.Reply, error) {
	<-ctx.Done()
	return {}, ctx.Err()
}

func firstText(request loop.Request) string { return textOf(request.Context.Messages[0]) }

func lastText(request loop.Request) string {
	return textOf(request.Context.Messages[len(request.Context.Messages)-1])
}

func textOf(message session.Message) string {
	var content []session.Content
	switch message := message.(type) {
	case session.UserMessage:
		content = message.Content
	case session.ToolResult:
		content = message.Content
	case session.AssistantMessage:
		return message.Text
	}
	var texts []string
	for _, part := range content {
		texts = append(texts, part.Text)
	}
	return strings.Join(texts, "\n")
}

type answers struct {
	mutex sync.Mutex
	lead  []string
}

func (a *answers) show(from Name, event loop.Event) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if finished, isFinished := event.(loop.TurnFinished); isFinished && from == LeadName {
		a.lead = append(a.lead, finished.Answer)
	}
}

func (a *answers) has(wanted string) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return strings.Contains(strings.Join(a.lead, "\n"), wanted)
}

func testOptions(t *testing.T, model fakeModel) (Options, *answers) {
	t.Helper()
	seen := &answers{}
	return {Home: t.TempDir(), Directory: t.TempDir(), Model: model, ModelID: "fake", Show: seen.show}, seen
}

func mustStart(t *testing.T, options Options) *Agent {
	t.Helper()
	lead, err := Start(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lead.Close() })
	return lead
}

func eventually(t *testing.T, isTrue func() bool) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); !isTrue(); time.Sleep(time.Millisecond) {
		failAfter(t, deadline)
	}
}

func failAfter(t *testing.T, deadline time.Time) {
	t.Helper()
	if time.Now().After(deadline) {
		t.Fatal("it did not happen in time")
	}
}
