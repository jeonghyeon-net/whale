package web_search

import (
	"context"
	"net/http"
	"uuid"
)

type Service struct {
	Name              string              `json:"name"`
	URL               string              `json:"url"`
	KeyHeader         string              `json:"key_header"`
	Key               string              `json:"key"`
	Tool              string              `json:"tool"`
	Arguments         map[string]Argument `json:"arguments"`
	MaxSilenceSeconds int                 `json:"max_silence_seconds"`

	refusals refusals
	find     finder
}

type finder func(ctx context.Context, service *Service, text query, count int) (answer, error)

type Argument string

const (
	ArgumentQuery      Argument = "query"
	ArgumentQueryList  Argument = "query_list"
	ArgumentMaxResults Argument = "max_results"
	ArgumentSession    Argument = "session"
)

func (s *Service) header() http.Header {
	header := http.Header{
		"User-Agent":   {"whale"},
		"Content-Type": {"application/json"},
		"Accept":       {"application/json, text/event-stream"},
	}
	if s.Key != "" {
		header.Set(s.KeyHeader, s.Key)
	}
	return header
}

var session = uuid.NewV4()
