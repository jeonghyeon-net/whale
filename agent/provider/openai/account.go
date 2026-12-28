package openai

import (
	"context"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const chatGPTUsagePage = "https://chatgpt.com/settings/usage"

type account struct {
	name     loop.AccountName
	index    int
	file     settingsFile
	auth     authServer
	mutex    sync.Mutex
	settings accountSettings
	renewal  *renewal
	unsaved  replacedToken
}

type sendRequest func(accountSettings) *openai_responses.Error

func (a *account) use(ctx context.Context, send sendRequest) *openai_responses.Error {
	settings, failure := a.credentials(ctx, "")
	if failure != nil {
		return failure
	}
	failure = send(settings)
	if failure == nil || settings.ChatGPT == nil {
		return failure
	}
	if failure.Kind == openai_responses.ErrorKindAuthentication {
		failure = a.useRenewed(ctx, settings.token(), send)
	}
	return withUsagePage(failure)
}

func (a *account) useRenewed(ctx context.Context, rejected bearerToken, send sendRequest) *openai_responses.Error {
	settings, failure := a.credentials(ctx, rejected)
	if failure != nil {
		return failure
	}
	return send(settings)
}

func withUsagePage(failure *openai_responses.Error) *openai_responses.Error {
	if failure == nil || failure.Kind != openai_responses.ErrorKindQuotaExhausted {
		return failure
	}
	explained := *failure
	explained.Message += " (see " + chatGPTUsagePage + ")"
	return &explained
}

func (a *account) credentials(ctx context.Context, rejected bearerToken) (accountSettings, *openai_responses.Error) {
	settings, work := a.currentOrRenewal(rejected)
	if work == nil {
		return settings, nil
	}
	select {
	case <-work.done:
		return work.settings, work.failure
	case <-ctx.Done():
		return {}, canceled(ctx)
	}
}

func (a *account) currentOrRenewal(rejected bearerToken) (accountSettings, *renewal) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.settings.isFresh() && a.settings.token() != rejected {
		return a.settings, nil
	}
	if a.renewal == nil {
		a.renewal = &renewal{done: make(chan struct{})}
		go a.finishRenewal(a.renewal, rejected)
	}
	return {}, a.renewal
}

func (a *account) replaceSettings(settings accountSettings) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.settings = settings
}
