package opencode

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type turn struct {
	model   *Model
	request loop.Request
	draft   *draft
}

func (m *Model) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	turn := turn{model: m, request: request, draft: &draft{model: m.choice.ID, show: request.Show}}
	return turn.tryAccounts(ctx, m.order(), nil)
}

func (t turn) tryAccounts(ctx context.Context, accounts []int, failures accountsError) (loop.Reply, error) {
	if len(accounts) == 0 {
		return {Message: t.draft.message()}, failures
	}
	account, provider := accounts[0], t.model.provider
	offer := t.model.offers[account]
	t.draft.restart()
	reply, failure := t.ask(ctx, offer)
	if failure == nil {
		provider.waitGuesses.forget(account)
		return reply, nil
	}
	if !isAccountProblem(failure) {
		return {Message: t.draft.message()}, failure
	}
	provider.block(ctx, account, failure)
	return t.tryAccounts(ctx, accounts[1:], append(failures, {account: offer.account.Name, cause: failure}))
}

func (t turn) ask(ctx context.Context, offer offer) (loop.Reply, loop.Failure) {
	if offer.model.speaks(apiResponses) {
		return t.askResponses(ctx, offer)
	}
	return t.askChat(ctx, offer)
}
