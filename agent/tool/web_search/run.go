package web_search

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"sync"
)

const queriesAtOnce = 4

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	count := cmp.Or(arguments.MaxResults, defaultMaxResults)
	outcomes := t.searchAll(ctx, arguments.Queries, count)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return t.describe(outcomes, count)
}

func (t Tool) searchAll(ctx context.Context, queries []query, count int) []outcome {
	outcomes := make([]outcome, len(queries))
	slots := make(chan struct{}, queriesAtOnce)
	var searches sync.WaitGroup
	for i, query := range queries {
		slots <- struct{}{}
		searches.Go(func() { outcomes[i] = t.searchThenLeave(ctx, query, count, slots) })
	}
	searches.Wait()
	return outcomes
}

func (t Tool) searchThenLeave(ctx context.Context, query query, count int, slots <-chan struct{}) outcome {
	defer func() { <-slots }()
	return t.searchAnywhere(ctx, query, count)
}
