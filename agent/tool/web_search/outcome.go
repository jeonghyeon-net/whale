package web_search

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

var errNoSources = errors.New("found nothing")

type outcome struct {
	query  query
	answer answer
	err    error
}

func (t Tool) searchAnywhere(ctx context.Context, query query, count int) outcome {
	found := outcome{query: query, err: errors.New("no search service answered")}
	ready := slices.DeleteFunc(slices.Clone(t.Services), (*Service).isResting)
	for index := 0; found.err != nil && ctx.Err() == nil && index < len(ready); index++ {
		found.try(ctx, ready[index], count)
	}
	if len(ready) == 0 && len(t.Services) > 0 {
		found.err = fmt.Errorf("%w; the next one can be asked in %s", found.err, t.shortestRest().Round(time.Second))
	}
	return found
}

func (t Tool) shortestRest() time.Duration {
	var rests []time.Duration
	for _, service := range t.Services {
		rests = append(rests, service.refusals.remaining())
	}
	return slices.Min(rests)
}

func (o *outcome) try(ctx context.Context, service *Service, count int) {
	answer, err := service.search(ctx, o.query, count)
	switch {
	case ctx.Err() != nil:
		o.err = ctx.Err()
	case errors.Is(err, errNoSources):
		o.err = errors.Join(o.err, fmt.Errorf("%s: %w", service.Name, err))
	case err != nil:
		service.refusals.add(waitOf(err))
		o.err = errors.Join(o.err, fmt.Errorf("%s: %w", service.Name, err))
	default:
		service.refusals.clear()
		service.refusals.rest(answer.wait)
		o.answer, o.err = answer, nil
	}
}

func (o outcome) isAnswered() bool { return o.err == nil }
func (o outcome) hasNoText() bool  { return o.answer.text == "" }
