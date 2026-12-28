package web_search

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"sync"
)

const maxConcurrentQueries = 4

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	maxResults := arguments.MaxResults
	if maxResults == 0 {
		maxResults = defaultMaxResults
	}
	budgeted := false
	for _, service := range t.Services {
		if service.find != nil {
			budgeted = true
			break
		}
	}
	if budgeted {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, freeSearchBudget)
		defer cancel()
	}
	outcomes := make([]outcome, len(arguments.Queries))
	var searches sync.WaitGroup
	slots := make(chan struct{}, maxConcurrentQueries)
	for i, query := range arguments.Queries {
		searches.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			outcomes[i] = t.searchAnywhere(ctx, query, maxResults)
		})
	}
	searches.Wait()
	if ctx.Err() != nil {
		if budgeted && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("search timed out after %s: %w", freeSearchBudget, ctx.Err())
		}
		return "", ctx.Err()
	}
	return t.describe(outcomes, maxResults)
}
