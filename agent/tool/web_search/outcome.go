package web_search

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

type outcome struct {
	query  query
	answer answer
	err    error
}

func (t Tool) searchAnywhere(ctx context.Context, query query, maxResults int) outcome {
	found := outcome{query: query, err: errors.New("no search service answered")}
	budgeted := false
	if slices.ContainsFunc(t.Services, func(service *Service) bool { return service.find != nil }) {
		budgeted = true
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, freeSearchBudget)
		defer cancel()
	}
	services := inOrder(t.Services)
	var cooling time.Duration
	attempted := 0
	for i := 0; found.err != nil && ctx.Err() == nil && i < len(services); i++ {
		if wait := services[i].refusals.remaining(); wait > 0 {
			if cooling == 0 || wait < cooling {
				cooling = wait
			}
			continue
		}
		attempted++
		found.try(ctx, services[i], maxResults)
	}
	switch {
	case found.err != nil && attempted == 0 && cooling > 0 && ctx.Err() == nil:
		found.err = fmt.Errorf("%w; all services are cooling down, next available in %s", found.err, cooling.Round(time.Second))
	case budgeted && errors.Is(ctx.Err(), context.DeadlineExceeded):
		found.err = fmt.Errorf("search timed out after %s: %w", freeSearchBudget, found.err)
	}
	return found
}

func (o *outcome) try(ctx context.Context, service *Service, maxResults int) {
	answer, err := service.search(ctx, o.query, maxResults)
	switch {
	case ctx.Err() != nil:
		o.err = ctx.Err()
	case err != nil:
		if !errors.Is(err, errNoResults) {
			service.refusals.add(waitOf(err))
		}
		o.err = errors.Join(o.err, fmt.Errorf("%s: %w", service.Name, err))
	default:
		service.refusals.clearIfIdle()
		o.answer, o.err = answer, nil
	}
}

func (o outcome) isAnswered() bool { return o.err == nil }
func (o outcome) hasNoText() bool  { return o.answer.text == "" }
