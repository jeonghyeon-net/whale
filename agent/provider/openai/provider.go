package openai

import (
	"cmp"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const (
	defaultBaseURL       = "https://api.openai.com/v1"
	defaultLimitDuration = time.Second
	defaultBlockDuration = 5 * time.Minute
)

type Provider struct {
	file     settingsFile
	options  settings
	baseURL  string
	auth     authServer
	mutex    sync.Mutex
	accounts []*account
	rotation *rotation
}

func Open(path string) (*Provider, error) {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	file := settingsFile{path: path}
	found, err := file.read()
	if err != nil {
		return nil, err
	}
	auth := authServer{
		url:        strings.TrimRight(cmp.Or(found.AuthURL, defaultAuthURL), "/"),
		maxSilence: cmp.Or(found.MaxSilenceSeconds.duration(), defaultMaxSilence),
	}
	provider := &Provider{
		file:     file,
		options:  found,
		baseURL:  strings.TrimRight(cmp.Or(found.BaseURL, defaultBaseURL), "/"),
		auth:     auth,
		rotation: newRotation(0),
	}
	for _, settings := range found.Accounts {
		provider.accept(settings)
	}
	return provider, nil
}

func (p *Provider) accept(settings accountSettings) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	isSame := func(known *account) bool { return known.name == settings.Name }
	if index := slices.IndexFunc(p.accounts, isSame); index >= 0 {
		p.accounts[index].replaceSettings(settings)
		p.rotation.block(index, 0)
		return
	}
	added := &account{name: settings.Name, index: len(p.accounts), file: p.file, auth: p.auth, settings: settings}
	p.accounts = append(p.accounts, added)
	p.rotation.add()
}

func (p *Provider) inOrder() ([]*account, *openai_responses.Error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if len(p.accounts) == 0 {
		return nil, unusable(errors.New("sign in or add an api key in " + p.file.path))
	}
	var ordered []*account
	for _, index := range p.rotation.order() {
		ordered = append(ordered, p.accounts[index])
	}
	return ordered, nil
}

func (p *Provider) block(account *account, failure *openai_responses.Error) accountsError {
	if failure == nil || !blocksAccount(failure.Kind) {
		return nil
	}
	p.rotation.block(account.index, cmp.Or(failure.RetryAfter, p.blockDuration(failure.Kind)))
	return {{account: account.name, cause: failure}}
}

func (p *Provider) blockDuration(kind openai_responses.ErrorKind) time.Duration {
	if kind == openai_responses.ErrorKindRateLimited {
		return defaultLimitDuration
	}
	return cmp.Or(p.options.BlockSeconds.duration(), defaultBlockDuration)
}
