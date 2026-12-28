package ollama

import (
	"context"
	"encoding/json/v2"
	"net/http"

	"github.com/jeonghyeon-net/whale/agent/session"
)

type modelList struct {
	Data []listedModel `json:"data"`
}

type listedModel struct {
	ID session.ModelID `json:"id"`
}

func (p *Provider) Models(ctx context.Context) ([]session.ModelID, error) {
	question := question{method: http.MethodGet, path: "/v1/models"}
	answer, err := p.askAnyAccount(ctx, question)
	if err != nil {
		return nil, err
	}
	var list modelList
	if err := json.Unmarshal(answer, &list); err != nil {
		return nil, unexpectedAnswer(question, err)
	}
	var ids []session.ModelID
	for _, model := range list.Data {
		ids = append(ids, model.ID)
	}
	return ids, nil
}
