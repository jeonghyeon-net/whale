package web_search

import (
	"context"
	"errors"
	"fmt"
)

type outcome struct {
	query  query
	answer answer
	err    error
}

func (t Tool) searchAnywhere(ctx context.Context, query query, maxResults int) outcome {
	found := outcome{query: query, err: errors.New("no search service answered")}
	services := inOrder(t.Services)
	for i := 0; found.err != nil && ctx.Err() == nil && i < len(services); i++ {
		found.try(ctx, services[i], maxResults)
	}
	return found
}

func (o *outcome) try(ctx context.Context, service *Service, maxResults int) {
	answer, err := service.search(ctx, o.query, maxResults)
	switch {
	case ctx.Err() != nil:
		o.err = ctx.Err()
	case err != nil:
		service.refusals.add(waitOf(err))
		o.err = errors.Join(o.err, fmt.Errorf("%s: %w", service.Name, err))
	default:
		service.refusals.clear()
		o.answer, o.err = answer, nil
	}
}

func (o outcome) isAnswered() bool { return o.err == nil }
func (o outcome) hasNoText() bool  { return o.answer.text == "" }
