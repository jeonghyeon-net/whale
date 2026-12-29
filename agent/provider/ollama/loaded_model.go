package ollama

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type loadedModels struct {
	Models []loadedModel `json:"models"`
}

type loadedModel struct {
	Name          session.ModelID `json:"name"`
	ContextLength int             `json:"context_length"`
}

func (p *Provider) contextTokens(ctx context.Context, id session.ModelID, offer answered[modelDetails]) int {
	longest, account := offer.answer.contextTokens(), p.accounts[offer.account]
	if account.URL == cloudURL || offer.answer.Details.Format == "" {
		return longest
	}
	loaded, err := p.load(ctx, id, account)
	if err != nil || loaded.ContextLength == 0 {
		return longest
	}
	return min(longest, loaded.ContextLength)
}

func (p *Provider) load(ctx context.Context, id session.ModelID, account account) (loadedModel, error) {
	body, err := json.Marshal(map[string]session.ModelID{"model": id})
	if err != nil {
		return {}, err
	}
	if _, err := p.fetch[loadedModels](ctx, account, {method: http.MethodPost, path: "/api/generate", body: body}); err != nil {
		return {}, err
	}
	running, err := p.fetch[loadedModels](ctx, account, {method: http.MethodGet, path: "/api/ps"})
	index := slices.IndexFunc(running.Models, func(one loadedModel) bool { return one.Name == id || one.Name == id+":latest" })
	if index < 0 {
		return {}, err
	}
	return running.Models[index], nil
}
