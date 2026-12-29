package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

type turn struct {
	model   *Model
	request loop.Request
	draft   *draft
}

func (m *Model) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	accounts, failure := m.accounts()
	if failure != nil {
		return {}, failure
	}
	turn := turn{model: m, request: request, draft: &draft{model: m.choice.ID, show: request.Show}}
	return turn.tryAccounts(ctx, accounts, nil)
}

func (t turn) tryAccounts(ctx context.Context, accounts []*account, failures accountsError) (loop.Reply, error) {
	if len(accounts) == 0 {
		return {Message: t.draft.message()}, failures
	}
	account, rotation := accounts[0], t.model.provider.rotation
	reply, failure, isSignInProblem := t.ask(ctx, account)
	if failure == nil {
		rotation.clear(account.index)
		return reply, nil
	}
	if ctx.Err() != nil || !isSignInProblem && !isAccountProblem(failure.Kind) {
		return {Message: t.draft.message()}, failure
	}
	rotation.block(account.index, failure.RetryAfter)
	return t.tryAccounts(ctx, accounts[1:], append(failures, {account: account.name, cause: failure}))
}

func (t turn) ask(ctx context.Context, account *account) (reply loop.Reply, failure *responses.Error, isSignInProblem bool) {
	failure, isSignInProblem = account.use(ctx, func(settings accountSettings) (failure *responses.Error) {
		reply, failure = attempt{turn: t, settings: settings}.run(ctx)
		return failure
	})
	return reply, failure, isSignInProblem
}
