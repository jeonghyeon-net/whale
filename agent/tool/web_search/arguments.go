package web_search

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type query string

type arguments struct {
	Queries    []query `json:"queries"`
	MaxResults int     `json:"max_results"`
}

const (
	defaultMaxResults = 10
	maxQueries        = 8
	maxResultsLimit   = 100
)

func parseArguments(data jsontext.Value) (arguments, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return parsed, fmt.Errorf("invalid arguments: %w", err)
	}
	return parsed, parsed.validate()
}

func (a arguments) validate() error {
	if len(a.Queries) == 0 {
		return errors.New("queries must contain at least one query")
	}
	if len(a.Queries) > maxQueries {
		return fmt.Errorf("queries must contain at most %d queries", maxQueries)
	}
	if a.MaxResults < 0 {
		return errors.New("max_results must not be negative")
	}
	if a.MaxResults > maxResultsLimit {
		return fmt.Errorf("max_results must be at most %d", maxResultsLimit)
	}
	if slices.ContainsFunc(a.Queries, query.isBlank) {
		return errors.New("each query must be a non-empty string")
	}
	return nil
}

func (q query) isBlank() bool {
	return strings.TrimSpace(string(q)) == ""
}
