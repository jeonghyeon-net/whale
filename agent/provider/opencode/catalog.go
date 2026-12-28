package opencode

import (
	"context"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type catalog map[session.ModelID]catalogModel

type catalogAnswer struct {
	Data []catalogModel `json:"data"`
}

func (p *Provider) catalog(ctx context.Context, service service) (catalog, error) {
	answer, err := fetch[catalogAnswer](ctx, {url: service.url + "/v1/models", header: anonymousHeader(), maxSilence: p.maxSilence})
	usable := catalog{}
	for _, model := range slices.DeleteFunc(answer.Data, service.refuses) {
		usable[model.ID] = model
	}
	return usable, err
}

func (s service) refuses(model catalogModel) bool {
	return !model.canChatWithTools() || s.plan == planBalance && model.Cost.isFree()
}
