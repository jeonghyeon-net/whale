package agent

import (
	"context"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

func sessionContent(text string) session.Content { return session.Content{Text: text} }

type hugeBudgetModel struct {
	seenMaxTokens int
}

func (*hugeBudgetModel) ContextTokens() int     { return 1_048_576 }
func (*hugeBudgetModel) OutputTokens() int      { return 262_144 }
func (*hugeBudgetModel) Efforts() []loop.Effort { return nil }
func (*hugeBudgetModel) ReadsImages() bool      { return false }
func (m *hugeBudgetModel) Reply(_ context.Context, request loop.Request) (loop.Reply, error) {
	m.seenMaxTokens = request.MaxTokens
	return loop.Reply{Message: sessionAssistant("ok")}, nil
}

func sessionAssistant(text string) session.AssistantMessage {
	return session.AssistantMessage{Model: "big", Text: text}
}

func TestModelBudgetsAreCappedAndRequestsCarryThem(t *testing.T) {
	model := &hugeBudgetModel{}
	options := Options{
		Home: t.TempDir(), Directory: t.TempDir(),
		Providers: map[loop.ProviderName]loop.Provider{"test": fakeProvider{"fake": model}},
		Route:     Route{Provider: "test", Model: "fake"},
		Show:      func(Name, loop.Event) {},
	}
	lead, err := Start(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	defer lead.Close()
	if got := lead.ContextTokens(); got != DefaultContextTokens {
		t.Fatalf("context budget = %d, want %d", got, DefaultContextTokens)
	}
	if got := lead.currentModel().OutputTokens(); got != DefaultOutputTokens {
		t.Fatalf("output budget = %d, want %d", got, DefaultOutputTokens)
	}
	lead.Send(sessionContent("hello"))
	if err := lead.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if model.seenMaxTokens != DefaultOutputTokens {
		t.Fatalf("request max tokens = %d, want %d", model.seenMaxTokens, DefaultOutputTokens)
	}

	options.ContextTokens, options.OutputTokens = 100_000, 8192
	lead2, err := Start(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	defer lead2.Close()
	if lead2.ContextTokens() != 100_000 || lead2.currentModel().OutputTokens() != 8192 {
		t.Fatalf("custom budgets = %d/%d", lead2.ContextTokens(), lead2.currentModel().OutputTokens())
	}
}
