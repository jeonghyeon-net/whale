package openai

import (
	"context"
	"errors"
	"time"
)

var (
	errPlanUsageHidden = errors.New("the sign-in works, but OpenAI shows plan usage only at " + chatGPTUsagePage)
	errKeyUsageHidden  = errors.New("the key works, but OpenAI shows its usage only at https://platform.openai.com/usage")
)

type AccountUsage struct {
	Account AccountName
	Windows []UsageWindow
	Problem error
}

type UsageWindow struct {
	Name        string
	UsedPercent float64
	ResetsAt    time.Time
}

func (p *Provider) Usage(ctx context.Context) []AccountUsage {
	p.mutex.Lock()
	accounts := p.accounts[:len(p.accounts):len(p.accounts)]
	p.mutex.Unlock()
	var usage []AccountUsage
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
