package opencode

import (
	"context"
	"errors"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

var errNoBalanceAPI = errors.New("OpenCode has no API for the balance: see Billing on https://opencode.ai/console")

func (p *Provider) Usage(ctx context.Context) []loop.AccountUsage {
	usages := make([]loop.AccountUsage, len(p.accounts))
	var waiting sync.WaitGroup
	for i, one := range p.accounts {
		waiting.Go(func() { usages[i] = p.usage(ctx, one) })
	}
	waiting.Wait()
	return usages
}

func (p *Provider) usage(ctx context.Context, account account) loop.AccountUsage {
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
