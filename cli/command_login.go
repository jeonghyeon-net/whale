package main

import (
	"cmp"
	"context"
	"strings"
	"sync/atomic"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func (c *chat) login(argument string) {
	provider, account, _ := strings.Cut(argument, " ")
	asked := login{home: c.launch.options.Home, provider: loop.ProviderName(provider), account: loop.AccountName(strings.TrimSpace(account))}
	providers := c.launch.options.Providers
	c.inBackground("signing in", func(ctx context.Context) (report func(), err error) {
		asked, opened, err := c.runLogin(ctx, asked, providers)
		return func() { c.useProvider(asked, opened) }, err
	})
}

func (c *chat) runLogin(ctx context.Context, asked login, providers map[loop.ProviderName]loop.Provider) (login, loop.Provider, error) {
	asked, err := c.completeLogin(ctx, asked)
	if err != nil {
		return asked, nil, err
	}
	opened, err := asked.run(ctx, providers[asked.provider], c)
	return asked, opened, err
}

func (c *chat) completeLogin(ctx context.Context, asked login) (login, error) {
	var err error
	if asked.provider == "" {
		asked.provider, err = c.askProvider(ctx)
	}
	if err := cmp.Or(err, checkProviderName(asked.provider)); err != nil {
		return asked, err
	}
	if asked.account == "" {
		answer, problem := c.wait(ctx, &picker{title: "Name for this account", choices: {{label: "main"}}, takesText: true})
		asked.account, err = loop.AccountName(cmp.Or(answer.text, "main")), problem
	}
	return asked, err
}

func (c *chat) askProvider(ctx context.Context) (loop.ProviderName, error) {
	names := providerNames()
	var choices []choice
	for _, name := range names {
		choices = append(choices, {label: string(name)})
	}
	answer, err := c.wait(ctx, &picker{title: "Provider", choices: choices})
	if err != nil {
		return "", err
	}
	return names[answer.indexes[0]], nil
}

func (c *chat) askKey(ctx context.Context, provider loop.ProviderName) (string, error) {
	answer, err := c.wait(ctx, &picker{title: "API key of " + string(provider), takesText: true, isSecret: true})
	return answer.text, err
}

func (c *chat) signIn(ctx context.Context, login func(ctx context.Context, show func(address string), pasted <-chan string) error) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	pasted := make(chan string, 1)
	var isWaiting atomic.Bool
	return login(ctx, func(address string) {
		c.update(func() { c.feed.addRaw("Sign in on this page:\n" + address) })
		openBrowser(address)
		go c.waitForPaste(ctx, stop, pasted, &isWaiting)
	}, pasted)
}

func (c *chat) waitForPaste(ctx context.Context, stop context.CancelFunc, pasted chan<- string, isWaiting *atomic.Bool) {
	if !isWaiting.CompareAndSwap(false, true) {
		return
	}
	defer isWaiting.Store(false)
	answer, err := c.wait(ctx, &picker{title: "Sign in on the page in your browser.\nIf it cannot come back here, paste the address it ends on.", takesText: true})
	if err != nil {
		stop()
		return
	}
	pasted <- answer.text
}

func (c *chat) useProvider(signedIn login, opened loop.Provider) {
	c.feed.note("Signed in to " + string(signedIn.provider) + " as " + string(signedIn.account))
	isNew := c.launch.options.Providers[signedIn.provider] != opened
	c.launch.options.Providers = withProvider(c.launch.options.Providers, signedIn.provider, opened)
	if c.lead == nil {
		c.chooseModel("")
		return
	}
	if !isNew {
		return
	}
	c.lead.AddProvider(signedIn.provider, opened)
	if route := c.lead.Route(); route.Provider == signedIn.provider {
		c.changeModel(route.Path(), route.Effort)
	}
}
