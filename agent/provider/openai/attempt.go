package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const unreadableReasoning responses.ErrorCode = "invalid_encrypted_content"

type attempt struct {
	turn
	settings    accountSettings
	startsFresh bool
}

func (a attempt) run(ctx context.Context) (loop.Reply, *responses.Error) {
	reply, failure := a.send(ctx)
	if failure != nil && failure.Code == unreadableReasoning {
		a.startsFresh = true
		return a.send(ctx)
	}
	return reply, failure
}

func (a attempt) send(ctx context.Context) (loop.Reply, *responses.Error) {
	a.draft.restart()
	request, err := a.convertRequest()
	if err != nil {
		return {}, {Kind: responses.ErrorKindInvalidRequest, Message: err.Error(), Cause: err}
	}
	provider := a.model.provider
	endpoint := responses.Endpoint{
		URL:        provider.baseURL + "/responses",
		Header:     a.settings.header(),
		MaxSilence: provider.options.MaxSilenceSeconds.duration(),
	}
	answer := &answer{draft: a.draft}
	var failure *responses.Error
	for event, err := range endpoint.Stream(ctx, request) {
		answer.add(event)
		failure = err
	}
	if failure != nil {
		return {}, failure
	}
	return answer.reply(a.settings.origin(), a.startsFresh), nil
}
