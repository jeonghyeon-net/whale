package openai

import (
	"context"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

type renewal struct {
	done     chan struct{}
	settings accountSettings
	failure  *openai_responses.Error
}

type replacedToken struct {
	old         refreshToken
	replacement chatGPT
}

func (a *account) finishRenewal(work *renewal, rejected bearerToken) {
	defer close(work.done)
	work.settings, work.failure = a.renew(rejected)
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if work.failure == nil {
		a.settings = work.settings
	}
	a.renewal = nil
}

func (a *account) renew(rejected bearerToken) (accountSettings, *openai_responses.Error) {
	lock, err := a.file.lock(context.Background())
	if err != nil {
		return {}, unusable(err)
	}
	defer lock.release()
	found, err := a.file.read()
	if err != nil {
		return {}, unusable(err)
	}
	saved, err := found.account(a.name)
	if err != nil {
		return {}, unusable(err)
	}
	if saved.isFresh() && saved.token() != rejected {
		return saved, nil
	}
	renewed, failure := a.refresh(saved)
	if failure != nil && saved.isUsable() && saved.token() != rejected {
		return saved, nil
	}
	return renewed, failure
}

func (a *account) refresh(saved accountSettings) (accountSettings, *openai_responses.Error) {
	if failure := a.replaceToken(*saved.ChatGPT); failure != nil {
		return {}, failure
	}
	saved.ChatGPT = new(a.unsaved.replacement)
	if err := a.file.put(saved); err != nil {
		return {}, unusable(err)
	}
	return saved, nil
}

func (a *account) replaceToken(old chatGPT) *openai_responses.Error {
	if old.RefreshToken == "" {
		return signInAgain("there is no refresh token")
	}
	if old.RefreshToken == a.unsaved.old {
		return nil
	}
	tokens, failure := a.auth.refresh(old)
	if failure == nil {
		a.unsaved = {old: old.RefreshToken, replacement: old.with(tokens)}
	}
	return failure
}
