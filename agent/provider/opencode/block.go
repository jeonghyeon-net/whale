package opencode

import (
	"context"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
	chat "github.com/jeonghyeon-net/whale/agent/protocol/openai_chat_completions"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

func (p *Provider) block(ctx context.Context, account int, failure loop.Failure) {
	wait := failure.RetryDelay()
	if wait <= 0 && errorKind(failure) == chat.ErrorKindQuotaExhausted {
		wait = p.limitedFor(ctx, p.accounts[account])
	}
	if wait <= 0 {
		wait = p.waitGuesses.next(account)
	}
	p.rotation.block(account, wait)
}

func (p *Provider) limitedFor(ctx context.Context, account account) time.Duration {
	usage, err := p.fetchUsage(ctx, account)
	if err != nil {
		return 0
	}
	return usage.limitedFor()
}

func isAccountProblem(failure loop.Failure) bool {
	switch errorKind(failure) {
	case chat.ErrorKindAuthentication, chat.ErrorKindPermission, chat.ErrorKindQuotaExhausted, chat.ErrorKindRateLimited:
		return true
	}
	return false
}

func errorKind(failure loop.Failure) chat.ErrorKind {
	switch failure := failure.(type) {
	case *chat.Error:
		return failure.Kind
	case *responses.Error:
		return chat.ErrorKind(failure.Kind)
	}
	return ""
}
