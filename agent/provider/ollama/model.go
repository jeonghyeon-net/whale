package ollama

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type Model struct {
	provider      *Provider
	choice        loop.ModelChoice
	accounts      []int
	contextTokens int
	efforts       []loop.Effort
	seesImages    bool
}

var _ loop.Model = (*Model)(nil)

func (p *Provider) Model(ctx context.Context, choice loop.ModelChoice) (loop.Model, error) {
	offers, err := p.modelDetails(ctx, choice.ID)
	if err != nil {
		return nil, err
	}
	first := offers[0].answer
	model := &Model{provider: p, choice: choice, contextTokens: math.MaxInt, efforts: first.efforts(), seesImages: first.seesImages()}
	for _, offer := range offers {
		model.accounts = append(model.accounts, offer.account)
		model.contextTokens = min(model.contextTokens, p.contextTokens(ctx, choice.ID, offer))
	}
	if model.OutputTokens() <= 0 {
		return nil, fmt.Errorf("Ollama did not report the context length of %s", choice.ID)
	}
	return model, nil
}

func (m *Model) order() []int {
	isUseless := func(account int) bool { return !slices.Contains(m.accounts, account) }
	return slices.DeleteFunc(m.provider.rotation.order(), isUseless)
}

func (m *Model) ContextTokens() int     { return m.contextTokens }
func (m *Model) OutputTokens() int      { return m.contextTokens / 4 }
func (m *Model) Efforts() []loop.Effort { return m.efforts }
func (m *Model) ReadsImages() bool      { return m.seesImages }
