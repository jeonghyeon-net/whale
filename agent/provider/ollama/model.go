package ollama

import (
	"context"
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type ModelChoice struct {
	ID     session.ModelID
	Effort protocol.ReasoningEffort
}

type Model struct {
	provider      *Provider
	choice        ModelChoice
	contextTokens int
	seesImages    bool
}

var _ loop.Model = (*Model)(nil)

func (p *Provider) Model(ctx context.Context, choice ModelChoice) (*Model, error) {
	details, err := p.modelDetails(ctx, choice.ID)
	if err != nil {
		return nil, err
	}
	model := &Model{provider: p, choice: choice, contextTokens: details.contextTokens(), seesImages: details.seesImages()}
	if model.OutputTokens() <= 0 {
		return nil, fmt.Errorf("Ollama did not report the context length of %s", choice.ID)
	}
	return model, nil
}

func (m *Model) ContextTokens() int { return m.contextTokens }
func (m *Model) OutputTokens() int  { return m.contextTokens / 4 }
