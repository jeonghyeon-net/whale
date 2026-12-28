package ollama

import (
	"context"
	"net/http"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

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
	answer, err := p.fetch[balance](ctx, account, {method: http.MethodGet, path: "/api/balance"})
	if err != nil {
		return {Account: account.Name, Problem: err}
	}
	return {Account: account.Name, Windows: answer.windows()}
}
