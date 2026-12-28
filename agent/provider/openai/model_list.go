package openai

import (
	"context"
	"net/http"
	"slices"
	"sync"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
	"github.com/jeonghyeon-net/whale/agent/session"
)

type modelList struct {
	PlanModels []planModel `json:"models"`
	APIModels  []apiModel  `json:"data"`
}

type planModel struct {
	Slug             session.ModelID `json:"slug"`
	Visibility       string          `json:"visibility"`
	ContextWindow    int             `json:"context_window"`
	MaxContextWindow int             `json:"max_context_window"`
	Efforts          []planEffort    `json:"supported_reasoning_levels"`
	Modalities       []modality      `json:"input_modalities"`
}

type planEffort struct {
	Effort loop.Effort `json:"effort"`
}

type modality string

func (m planModel) efforts() []loop.Effort {
	var efforts []loop.Effort
	for _, level := range m.Efforts {
		efforts = append(efforts, level.Effort)
	}
	return efforts
}

func (m planModel) readsImages() bool {
	return m.Modalities == nil || slices.Contains(m.Modalities, "image")
}

type apiModel struct {
	ID session.ModelID `json:"id"`
}

type offer struct {
	account *account
	isPlan  bool
	models  []offeredModel
	failure *openai_responses.Error
}

type offeredModel struct {
	id          session.ModelID
	limits      modelLimits
	efforts     []loop.Effort
	readsImages bool
	isHidden    bool
}

func (l modelList) offered() []offeredModel {
	var models []offeredModel
	for _, model := range l.PlanModels {
		models = append(models, {id: model.Slug, limits: model.limits(), efforts: model.efforts(), readsImages: model.readsImages(), isHidden: model.Visibility != "list"})
	}
	for _, model := range l.APIModels {
		models = append(models, {id: model.ID, limits: apiModelLimits(model.ID), readsImages: true})
	}
	return models
}

func (o offer) find(id session.ModelID) (offeredModel, bool) {
	index := slices.IndexFunc(o.models, func(model offeredModel) bool { return model.id == id })
	if index < 0 {
		return {}, false
	}
	return o.models[index], true
}

func (p *Provider) offers(ctx context.Context, accounts []*account) []offer {
	offers := make([]offer, len(accounts))
	var requests sync.WaitGroup
	for index, account := range accounts {
		requests.Go(func() { offers[index] = p.ask(ctx, account) })
	}
	requests.Wait()
	return offers
}

func (p *Provider) ask(ctx context.Context, account *account) offer {
	answer := offer{account: account}
	answer.failure = account.use(ctx, func(settings accountSettings) *openai_responses.Error {
		list, failure := p.listModels(ctx, settings)
		answer.models = list.offered()
		answer.isPlan = settings.ChatGPT != nil
		return failure
	})
	return answer
}

func (p *Provider) listModels(ctx context.Context, settings accountSettings) (modelList, *openai_responses.Error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return {}, unusable(err)
	}
	request.Header = settings.header()
	return fetch[modelList](request, p.auth.maxSilence)
}
