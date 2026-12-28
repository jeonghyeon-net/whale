package opencode

import (
	"context"
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type ModelChoice struct {
	ID     session.ModelID
	Effort chat.ReasoningEffort
}

type Model struct {
	choice   ModelChoice
	provider *Provider
	offers   []offer
	limit    tokenLimit
}

type offer struct {
	account account
	model   catalogModel
}

var _ loop.Model = (*Model)(nil)

func (p *Provider) Model(ctx context.Context, choice ModelChoice) (*Model, error) {
	catalogs, err := p.catalogs(ctx)
	if err != nil {
		return nil, err
	}
	created := &Model{choice: choice, provider: p}
	for _, one := range p.accounts {
		created.offers = append(created.offers, {account: one, model: catalogs[one.service()][choice.ID]})
	}
	if len(created.order()) == 0 {
		return nil, fmt.Errorf("no OpenCode account offers a chat model with tools named %q", choice.ID)
	}
	created.limit = created.smallestLimit()
	return created, nil
}

func (m *Model) smallestLimit() tokenLimit {
	var limits []tokenLimit
	for _, account := range m.order() {
		limits = append(limits, m.offers[account].model.Limit.withRoomForInput())
	}
	return slices.MinFunc(limits, compareUsable)
}

func (m *Model) ContextTokens() int { return m.limit.Context }
func (m *Model) OutputTokens() int  { return m.limit.Output }

func (m *Model) order() []int {
	return slices.DeleteFunc(m.provider.rotation.order(), func(account int) bool { return m.offers[account].model.ID == "" })
}
