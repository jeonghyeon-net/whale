package openai

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

var (
	errPlanUsageHidden = errors.New("the sign-in works; to see its usage here, sign in to the Codex CLI with the same account, or open " + chatGPTUsagePage)
	errKeyUsageHidden  = errors.New("the key works, but OpenAI shows its usage only at https://platform.openai.com/usage")
)

func (p *Provider) Usage(ctx context.Context) []loop.AccountUsage {
	p.mutex.Lock()
	accounts := p.accounts[:len(p.accounts):len(p.accounts)]
	p.mutex.Unlock()
	askCodex := sync.OnceValues(func() (codexUsage, error) { return readCodexUsage(ctx) })
	var usage []loop.AccountUsage
	for _, offer := range p.offers(ctx, accounts) {
		usage = append(usage, offer.usage(askCodex))
	}
	return usage
}

func (o offer) usage(askCodex func() (codexUsage, error)) loop.AccountUsage {
	name := o.account.name
	if o.failure != nil {
		return {Account: name, Problem: o.failure}
	}
	if !o.isPlan {
		return {Account: name, Problem: errKeyUsageHidden}
	}
	codex, err := askCodex()
	if err != nil || codex.Email == "" || !strings.EqualFold(codex.Email, o.account.email()) {
		return {Account: name, Problem: errPlanUsageHidden}
	}
	return {Account: name, Windows: codex.Windows}
}

func (a *account) email() string {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.settings.ChatGPT.Email
}
