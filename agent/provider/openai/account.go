package openai

import (
	"context"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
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

type sendRequest func(accountSettings) *responses.Error

func (a *account) use(ctx context.Context, send sendRequest) (failure *responses.Error, isSignInProblem bool) {
	settings, failure := a.credentials(ctx, "")
	if failure != nil {
		return failure, true
	}
	failure = send(settings)
	if failure == nil || settings.ChatGPT == nil {
		return failure, false
	}
	if failure.Kind == responses.ErrorKindAuthentication {
		failure, isSignInProblem = a.useRenewed(ctx, settings.token(), send)
	}
	return withUsagePage(failure), isSignInProblem
}

func (a *account) useRenewed(ctx context.Context, rejected bearerToken, send sendRequest) (failure *responses.Error, isSignInProblem bool) {
	settings, failure := a.credentials(ctx, rejected)
	if failure != nil {
		return failure, true
	}
	return send(settings), false
}

func withUsagePage(failure *responses.Error) *responses.Error {
	if failure == nil || failure.Kind != responses.ErrorKindQuotaExhausted {
		return failure
	}
	explained := *failure
	explained.Message += " (see " + chatGPTUsagePage + ")"
	return &explained
}

func (a *account) credentials(ctx context.Context, rejected bearerToken) (accountSettings, *responses.Error) {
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
