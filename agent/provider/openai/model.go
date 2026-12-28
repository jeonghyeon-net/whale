package openai

import (
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

type Model struct {
	provider *Provider
	choice   loop.ModelChoice
	limits   modelLimits
	without  []*account
}

var _ loop.Model = (*Model)(nil)

func (m *Model) ContextTokens() int { return m.limits.ContextTokens }
func (m *Model) OutputTokens() int  { return m.limits.OutputTokens }

func (m *Model) consider(offer offer) {
	found, isOffered := offer.find(m.choice.ID)
	switch {
	case !isOffered && offer.failure == nil:
		m.without = append(m.without, offer.account)
	case isOffered && m.limits == modelLimits{}:
		m.limits = found.limits
	case isOffered:
		m.limits = m.limits.atMost(found.limits)
	}
}

func (m *Model) accounts() ([]*account, *openai_responses.Error) {
	ordered, failure := m.provider.inOrder()
	isUseless := func(account *account) bool { return slices.Contains(m.without, account) }
	return slices.DeleteFunc(ordered, isUseless), failure
}
