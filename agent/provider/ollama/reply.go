package ollama

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
)

type turn struct {
	model   *Model
	request chat.Request
	draft   *draft
}

func (m *Model) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	turn := turn{model: m, request: m.convertRequest(request), draft: &draft{model: m.choice.ID, show: request.Show}}
	return turn.tryAccounts(ctx, m.provider.rotation.order(), nil)
}

func (t turn) tryAccounts(ctx context.Context, accounts []int, failures accountsError) (loop.Reply, error) {
	if len(accounts) == 0 {
		return {Message: t.draft.message()}, failures
	}
	account, provider := accounts[0], t.model.provider
	t.draft.restart()
	reply, failure := t.ask(ctx, provider.accounts[account])
	if failure == nil {
		provider.rotation.clear(account)
		return reply, nil
	}
	if !isAccountProblem(failure.Kind) {
		return {Message: t.draft.message()}, failure
	}
	provider.rotation.block(account, failure.RetryAfter)
	return t.tryAccounts(ctx, accounts[1:], append(failures, {account: provider.accounts[account].Name, cause: failure}))
}

func isAccountProblem(kind chat.ErrorKind) bool {
	switch kind {
	case chat.ErrorKindAuthentication, chat.ErrorKindPermission, chat.ErrorKindQuotaExhausted, chat.ErrorKindRateLimited:
		return true
	}
	return false
}
