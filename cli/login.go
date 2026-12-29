package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type browserLogin interface {
	HasAccounts() bool
	Login(ctx context.Context, name loop.AccountName, show func(address string), pasted <-chan string) error
}

type loginGuide interface {
	askKey(ctx context.Context, provider loop.ProviderName) (string, error)
	signIn(ctx context.Context, login func(ctx context.Context, show func(address string), pasted <-chan string) error) error
}

type login struct {
	home     string
	provider loop.ProviderName
	account  loop.AccountName
}

func (l login) run(ctx context.Context, known loop.Provider, guide loginGuide) (loop.Provider, error) {
	if save := keySavers[l.provider]; save != nil {
		return l.withKey(ctx, save, guide)
	}
	opened, err := l.open(known)
	if err != nil {
		return nil, err
	}
	signingIn, canSignIn := opened.(browserLogin)
	if !canSignIn {
		return nil, fmt.Errorf(say.loginNoLogin, l.provider, settingsPath(l.home, l.provider))
	}
	return opened, guide.signIn(ctx, func(ctx context.Context, show func(address string), pasted <-chan string) error {
		return signingIn.Login(ctx, l.account, show, pasted)
	})
}

func (l login) open(known loop.Provider) (loop.Provider, error) {
	if known != nil {
		return known, nil
	}
	return openProvider(l.home, l.provider)
}

func (l login) withKey(ctx context.Context, save keySaver, guide loginGuide) (loop.Provider, error) {
	key, err := guide.askKey(ctx, l.provider)
	if err := cmp.Or(err, checkKey(key)); err != nil {
		return nil, err
	}
	if err := save(settingsPath(l.home, l.provider), l.account, key); err != nil {
		return nil, err
	}
	return openProvider(l.home, l.provider)
}

func checkKey(key string) error {
	if key == "" {
		return errors.New(say.loginNoKey)
	}
	return nil
}
