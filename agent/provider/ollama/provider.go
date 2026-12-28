package ollama

import (
	"context"
	"errors"
)

type Provider struct {
	accounts []account
	rotation *rotation
}

func Open(path string) (*Provider, error) {
	accounts, err := readSettings(path)
	if err != nil {
		return nil, err
	}
	return &Provider{accounts: accounts, rotation: newRotation(len(accounts))}, nil
}

func (p *Provider) askAnyAccount(ctx context.Context, question question) ([]byte, error) {
	var answer []byte
	var failures error
	for order := p.rotation.order(); answer == nil && len(order) > 0; order = order[1:] {
		var failure error
		answer, failure = p.accounts[order[0]].ask(ctx, question)
		failures = errors.Join(failures, failure)
	}
	if answer == nil {
		return nil, failures
	}
	return answer, nil
}
