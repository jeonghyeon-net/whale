package ollama

import (
	"context"
	"fmt"
	"net/http"
	"slices"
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
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &Provider{
		accounts:   read.Accounts,
		rotation:   newRotation(len(read.Accounts)),
		maxSilence: time.Duration(read.MaxSilenceSeconds) * time.Second,
	}, nil
}

type modelList struct {
	Data []listedModel `json:"data"`
}

type listedModel struct {
	ID session.ModelID `json:"id"`
}

func (p *Provider) Models(ctx context.Context) ([]session.ModelID, error) {
	lists, err := p.askAll[modelList](ctx, {method: http.MethodGet, path: "/v1/models"})
	var ids []session.ModelID
	for _, list := range lists {
		ids = append(ids, list.answer.idsMissingIn(ids)...)
	}
	return ids, err
}

func (l modelList) idsMissingIn(known []session.ModelID) []session.ModelID {
	var ids []session.ModelID
	isKnown := func(model listedModel) bool { return slices.Contains(known, model.ID) }
	for _, model := range slices.DeleteFunc(slices.Clone(l.Data), isKnown) {
		ids = append(ids, model.ID)
	}
	return ids
}
