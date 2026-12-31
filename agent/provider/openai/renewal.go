package openai

import (
	"context"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

type renewal struct {
	done     chan struct{}
	settings accountSettings
	failure  *responses.Error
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

func (a *account) renew(rejected bearerToken) (accountSettings, *responses.Error) {
	ctx, cancel := context.WithTimeout(context.Background(), fileLockWait)
	defer cancel()
	// Keep the settings lock across the network refresh: it makes concurrent
	// processes share one refresh-token rotation and lets the save re-read
	// hand edits made while the refresh was in flight.
	lock, err := a.file.lock(ctx)
	if err != nil {
		return {}, unavailable(err)
	}
	defer lock.release()
	found, err := a.file.read()
	if err != nil {
		return {}, unavailable(err)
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

func (a *account) refresh(saved accountSettings) (accountSettings, *responses.Error) {
	if failure := a.replaceToken(*saved.ChatGPT); failure != nil {
		return {}, failure
	}
	saved.ChatGPT = new(a.unsaved.replacement)
	if err := a.file.put(saved); err != nil {
		return {}, unavailable(err)
	}
	a.unsaved = {}
	return saved, nil
}

func (a *account) replaceToken(old chatGPT) *responses.Error {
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
