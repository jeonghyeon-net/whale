package ollama

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (p *Provider) Usage(ctx context.Context) []loop.AccountUsage {
	usages := make([]loop.AccountUsage, len(p.accounts))
	var group sync.WaitGroup
	for i, account := range p.accounts {
		group.Go(func() { usages[i] = account.usage(ctx) })
	}
	group.Wait()
	return usages
}

func (a account) usage(ctx context.Context) loop.AccountUsage {
	question := question{method: http.MethodGet, path: "/api/balance"}
	answer, err := a.ask(ctx, question)
	if err != nil {
		return {Account: a.Name, Problem: err}
	}
	var balance balance
	if err := json.Unmarshal(answer, &balance); err != nil {
		return {Account: a.Name, Problem: unexpectedAnswer(question, err)}
	}
	return {Account: a.Name, Windows: balance.windows()}
}
