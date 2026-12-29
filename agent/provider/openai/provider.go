package openai

import (
	"cmp"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

const (
	defaultBaseURL = "https://api.openai.com/v1"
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
		maxSilence: found.MaxSilenceSeconds.duration(),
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
		p.rotation.clear(index)
		return
	}
	added := &account{name: settings.Name, index: len(p.accounts), file: p.file, auth: p.auth, settings: settings}
	p.accounts = append(p.accounts, added)
	p.rotation.add()
}

func (p *Provider) HasAccounts() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return len(p.accounts) > 0
}

func (p *Provider) inOrder() ([]*account, *responses.Error) {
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
