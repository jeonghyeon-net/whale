package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

func (m *Model) Reply(ctx context.Context, request loop.Request) (loop.Reply, error) {
	accounts, failure := m.accounts()
	if failure != nil {
		return {}, failure
	}
	var reply loop.Reply
	var failures accountsError
	screen := &screen{show: request.Show}
	isSettled := false
	for index := 0; index < len(accounts) && !isSettled; index++ {
		reply, failure = m.replyFrom(ctx, accounts[index], request, screen)
		blocked := m.provider.block(accounts[index], failure)
		failures = append(failures, blocked...)
		isSettled = len(blocked) == 0
	}
	switch {
	case !isSettled:
		return reply, failures
	case failure != nil:
		return reply, failure
	}
	return reply, nil
}

func (m *Model) replyFrom(ctx context.Context, account *account, request loop.Request, screen *screen) (loop.Reply, *openai_responses.Error) {
	screen.restart()
	var reply loop.Reply
	failure := account.use(ctx, func(settings accountSettings) *openai_responses.Error {
		var failure *openai_responses.Error
		reply, failure = attempt{model: m, settings: settings, request: request, screen: screen}.run(ctx)
		return failure
	})
	return reply, failure
}
