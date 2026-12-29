package opencode

import (
	"context"
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type Model struct {
	choice   loop.ModelChoice
	provider *Provider
	offers   []offer
	limit    tokenLimit
}

type offer struct {
	account account
	model   catalogModel
}

var _ loop.Model = (*Model)(nil)

func (p *Provider) Model(ctx context.Context, choice loop.ModelChoice) (loop.Model, error) {
	catalogs, err := p.catalogs(ctx)
	created := &Model{choice: choice, provider: p}
	for _, one := range p.accounts {
		created.offers = append(created.offers, {account: one, model: catalogs[one.service()][choice.ID]})
	}
	if len(created.order()) == 0 && err != nil {
		return nil, err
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

func (m *Model) Efforts() []loop.Effort {
	return m.offers[m.order()[0]].model.Capabilities.Reasoning.Efforts
}

func (m *Model) ReadsImages() bool {
	refusesImages := func(account int) bool {
		return !slices.Contains(m.offers[account].model.Modalities.Input, "image/png")
	}
	return !slices.ContainsFunc(m.order(), refusesImages)
}

func (m *Model) order() []int {
	return slices.DeleteFunc(m.provider.rotation.order(), func(account int) bool { return m.offers[account].model.ID == "" })
}
