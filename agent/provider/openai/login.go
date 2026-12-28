package openai

import (
	"context"
	"errors"
	"fmt"
	"uuid"
)

type LoginSteps struct {
	Show   func(address string)
	Pasted <-chan string
}

func (p *Provider) Login(ctx context.Context, name AccountName, steps LoginSteps) error {
	attempt, err := p.startLogin(ctx, name)
	if err != nil {
		return err
	}
	server, err := startCallbackServer(attempt.state)
	if err != nil {
		return err
	}
	defer server.stop()
	steps.Show(attempt.address(p.auth, server.redirectURL))
	answer, err := attempt.wait(ctx, server.callbacks, steps.Pasted)
	if err != nil {
		return err
	}
	signedIn, err := attempt.finish(ctx, p.auth, server.redirectURL, answer)
	if err != nil {
		return err
	}
	return p.saveLogin(context.WithoutCancel(ctx), {Name: name, ChatGPT: &signedIn})
}

func (p *Provider) startLogin(ctx context.Context, name AccountName) (loginAttempt, error) {
	if name == "" {
		return {}, errors.New("the account needs a name")
	}
	lock, err := p.file.lock(ctx)
	if err != nil {
		return {}, err
	}
	defer lock.release()
	found, err := p.file.read()
	if err != nil {
		return {}, err
	}
	if found.HostID == "" {
		found.HostID = hostID("urn:uuid:" + uuid.NewV4().String())
		err = p.file.write(found)
	}
	known, _ := found.account(name)
	if known.APIKey != "" {
		return {}, fmt.Errorf("account %q uses an api key; choose another name", name)
	}
	if known.ChatGPT == nil {
		known.ChatGPT = {}
	}
	return newLoginAttempt(found.HostID, *known.ChatGPT), err
}

func (p *Provider) saveLogin(ctx context.Context, signedIn accountSettings) error {
	lock, err := p.file.lock(ctx)
	if err != nil {
		return err
	}
	defer lock.release()
	if err := p.file.put(signedIn); err != nil {
		return err
	}
	p.accept(signedIn)
	return nil
}
