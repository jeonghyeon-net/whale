package ollama

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	protocol "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
)

type attempts struct {
	model       *Model
	chatRequest protocol.Request
	show        func(loop.Delta)
	reply       loop.Reply
	failure     *protocol.Error
	failures    accountsError
}

func (m *Model) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	attempts := attempts{model: m, chatRequest: m.chatRequest(request), show: request.Show}
	wantsAnother := true
	for order := m.provider.rotation.order(); wantsAnother && len(order) > 0; order = order[1:] {
		wantsAnother = attempts.try(ctx, order[0])
	}
	if wantsAnother {
		return attempts.reply, attempts.failures
	}
	if attempts.failure != nil {
		return attempts.reply, attempts.failure
	}
	return attempts.reply, nil
}

func (a *attempts) try(ctx context.Context, i int) (wantsAnother bool) {
	if a.reply.Message.Text != "" || a.reply.Message.Reasoning != "" {
		a.show({Restarted: true})
	}
	provider := a.model.provider
	account := provider.accounts[i]
	a.reply, a.failure = a.model.stream(ctx, account.chatEndpoint(), a.chatRequest, a.show)
	if a.failure == nil || !isAccountProblem(a.failure.Kind) {
		return false
	}
	provider.rotation.block(i, blockDuration(a.failure))
	a.failures = append(a.failures, {account: account.Name, cause: a.failure})
	return true
}

func isAccountProblem(kind protocol.ErrorKind) bool {
	switch kind {
	case protocol.ErrorKindAuthentication, protocol.ErrorKindPermission,
		protocol.ErrorKindQuotaExhausted, protocol.ErrorKindRateLimited:
		return true
	}
	return false
}

func blockDuration(failure *protocol.Error) time.Duration {
	shortest := 5 * time.Minute
	if failure.Kind == protocol.ErrorKindRateLimited {
		shortest = time.Second
	}
	return max(failure.RetryAfter, shortest)
}
