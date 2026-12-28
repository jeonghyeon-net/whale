package openai

import (
	"context"
	"errors"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

var (
	errPlanUsageHidden = errors.New("the sign-in works, but OpenAI shows plan usage only at " + chatGPTUsagePage)
	errKeyUsageHidden  = errors.New("the key works, but OpenAI shows its usage only at https://platform.openai.com/usage")
)

func (p *Provider) Usage(ctx context.Context) []loop.AccountUsage {
	p.mutex.Lock()
	accounts := p.accounts[:len(p.accounts):len(p.accounts)]
	p.mutex.Unlock()
	var usage []loop.AccountUsage
	for _, offer := range p.offers(ctx, accounts) {
		usage = append(usage, {Account: offer.account.name, Problem: offer.usageProblem()})
	}
	return usage
}

func (o offer) usageProblem() error {
	if o.failure != nil {
		return o.failure
	}
	if o.isPlan {
		return errPlanUsageHidden
	}
	return errKeyUsageHidden
}
