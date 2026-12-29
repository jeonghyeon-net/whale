package opencode

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type Provider struct {
	accounts   []account
	rotation   *rotation
	maxSilence time.Duration
}

func Open(path string) (*Provider, error) {
	read, err := readSettings(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w; it must look like %s", path, err, settingsExample)
	}
	return &Provider{
		accounts:   read.Accounts,
		rotation:   newRotation(len(read.Accounts)),
		maxSilence: time.Duration(read.MaxSilenceSeconds) * time.Second,
	}, nil
}

func (p *Provider) Models(ctx context.Context) ([]session.ModelID, error) {
	catalogs, err := p.catalogs(ctx)
	all := catalog{}
	for _, one := range catalogs {
		maps.Copy(all, one)
	}
	if len(all) == 0 && err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(all)), nil
}

func (p *Provider) catalogs(ctx context.Context) (map[service]catalog, error) {
	catalogs := map[service]catalog{}
	for _, one := range p.accounts {
		catalogs[one.service()] = nil
	}
	services := slices.Collect(maps.Keys(catalogs))
	loaded, problems := make([]catalog, len(services)), make([]error, len(services))
	var loading sync.WaitGroup
	for index, one := range services {
		loading.Go(func() { loaded[index], problems[index] = p.catalog(ctx, one) })
	}
	loading.Wait()
	for index, one := range services {
		catalogs[one] = loaded[index]
	}
	return catalogs, errors.Join(problems...)
}
