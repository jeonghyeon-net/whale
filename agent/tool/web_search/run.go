package web_search

import (
	"context"
	"encoding/json/jsontext"
	"sync"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	outcomes := make([]outcome, len(arguments.Queries))
	var searches sync.WaitGroup
	for i, query := range arguments.Queries {
		searches.Go(func() { outcomes[i] = t.searchAnywhere(ctx, query, arguments.MaxResults) })
	}
	searches.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return t.describe(outcomes, arguments.MaxResults)
}
