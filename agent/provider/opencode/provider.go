package opencode

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Provider struct {
	accounts    []account
	rotation    *rotation
	waitGuesses *waitGuesses
	maxSilence  time.Duration
}

func Open(path string) (*Provider, error) {
	read, err := readSettings(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w; it must look like %s", path, err, settingsExample)
	}
	return &Provider{
		accounts:    read.Accounts,
		rotation:    newRotation(len(read.Accounts)),
		waitGuesses: newWaitGuesses(len(read.Accounts)),
		maxSilence:  time.Duration(read.MaxSilenceSeconds) * time.Second,
	}, nil
}

func (p *Provider) Models(ctx context.Context) ([]session.ModelID, error) {
	catalogs, err := p.catalogs(ctx)
	if err != nil {
		return nil, err
	}
	all := catalog{}
	for _, one := range catalogs {
		maps.Copy(all, one)
	}
	return slices.Sorted(maps.Keys(all)), nil
}

func (p *Provider) catalogs(ctx context.Context) (map[service]catalog, error) {
	catalogs := map[service]catalog{}
	for _, one := range p.accounts {
		catalogs[one.service()] = nil
	}
	var problems []error
	for service := range catalogs {
		loaded, err := p.catalog(ctx, service)
		catalogs[service] = loaded
		problems = append(problems, err)
	}
	return catalogs, errors.Join(problems...)
}
