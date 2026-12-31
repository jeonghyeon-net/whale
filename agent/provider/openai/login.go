package openai

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

var fileLockWait = 5 * time.Second

func (p *Provider) Login(ctx context.Context, name loop.AccountName, show func(address string), pasted <-chan string) error {
	attempt, err := p.startLogin(ctx, name)
	if err != nil {
		return err
	}
	signedIn, err := attempt.run(ctx, p.auth, show, pasted)
	if rejected, isRejected := errors.AsType[errCodeRejected](err); isRejected {
		attempt.known.ClientID = rejected.issued
		signedIn, err = newLoginAttempt(attempt.host, attempt.known).run(ctx, p.auth, show, pasted)
	}
	if err != nil {
		return err
	}
	return p.saveLogin(ctx, {Name: name, ChatGPT: &signedIn})
}

func (p *Provider) startLogin(ctx context.Context, name loop.AccountName) (loginAttempt, error) {
	if name == "" {
		return {}, errors.New("the account needs a name")
	}
	ctx, cancel := context.WithTimeout(ctx, fileLockWait)
	defer cancel()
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
	ctx, cancel := context.WithTimeout(ctx, fileLockWait)
	defer cancel()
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
