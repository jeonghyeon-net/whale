package opencode

import (
	"context"
	"errors"
	"sync"
	"time"
)

var errNoBalanceAPI = errors.New("OpenCode has no API for the balance: see Billing on https://opencode.ai/console")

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
	usages := make([]AccountUsage, len(p.accounts))
	var waiting sync.WaitGroup
	for i, one := range p.accounts {
		waiting.Go(func() { usages[i] = p.usage(ctx, one) })
	}
	waiting.Wait()
	return usages
}

func (p *Provider) usage(ctx context.Context, account account) AccountUsage {
	answer, err := p.fetchUsage(ctx, account)
	if err != nil {
		return {Account: account.Name, Problem: err}
	}
	return {Account: account.Name, Windows: answer.windows()}
}

func (p *Provider) fetchUsage(ctx context.Context, account account) (usageAnswer, error) {
	if account.service().plan == planBalance {
		return {}, errNoBalanceAPI
	}
	url := account.service().url + "/v1/usage"
	answer, err := fetch[usageAnswer](ctx, {url: url, header: account.header(), maxSilence: p.maxSilence})
	if err != nil {
		return {}, err
	}
	return answer, answer.check()
}
