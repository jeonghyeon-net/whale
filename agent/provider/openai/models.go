package openai

import (
	"context"
	"fmt"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type ModelChoice struct {
	ID     session.ModelID
	Effort openai_responses.ReasoningEffort
}

func (p *Provider) Models(ctx context.Context) ([]session.ModelID, error) {
	accounts, failure := p.inOrder()
	if failure != nil {
		return nil, failure
	}
	offers := p.offers(ctx, accounts)
	if failures := failuresOf(offers); len(failures) == len(offers) {
		return nil, failures
	}
	var ids []session.ModelID
	for _, offer := range offers {
		ids = append(ids, offer.idsMissingIn(ids)...)
	}
	return ids, nil
}

func (p *Provider) Model(ctx context.Context, choice ModelChoice) (*Model, error) {
	accounts, failure := p.inOrder()
	if failure != nil {
		return nil, failure
	}
	model := &Model{provider: p, choice: choice}
	offers := p.offers(ctx, accounts)
	for _, offer := range offers {
		model.consider(offer)
	}
	if model.limits != (modelLimits{}) {
		model.limits = p.options.Models[choice.ID].or(model.limits)
		return model, nil
	}
	if failures := failuresOf(offers); len(failures) > 0 {
		return nil, failures
	}
	return nil, fmt.Errorf("no OpenAI account offers the model %q", choice.ID)
}

func (o offer) idsMissingIn(known []session.ModelID) []session.ModelID {
	var ids []session.ModelID
	isUnwanted := func(model offeredModel) bool { return model.isHidden || slices.Contains(known, model.id) }
	for _, model := range slices.DeleteFunc(slices.Clone(o.models), isUnwanted) {
		ids = append(ids, model.id)
	}
	return ids
}

func failuresOf(offers []offer) accountsError {
	var failures accountsError
	hasWorked := func(offer offer) bool { return offer.failure == nil }
	for _, offer := range slices.DeleteFunc(slices.Clone(offers), hasWorked) {
		failures = append(failures, {account: offer.account.name, cause: offer.failure})
	}
	return failures
}
