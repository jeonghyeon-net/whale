package web_search

import (
	"context"
	"strings"
)

type mwmblPage struct {
	URL     string      `json:"url"`
	Title   mwmblPieces `json:"title"`
	Extract mwmblPieces `json:"extract"`
}

type mwmblPieces []struct {
	Value string `json:"value"`
}

func searchMwmbl(ctx context.Context, service *Service, text query, _ int) (answer, error) {
	pages, err := fetchJSON[[]mwmblPage](ctx, service, {"s": {string(text)}})
	var found answer
	for _, page := range pages {
		found.sources = append(found.sources, {URL: page.URL, Title: page.Title.text(), Excerpts: {page.Extract.text()}})
	}
	return found, err
}

func (p mwmblPieces) text() string {
	var text strings.Builder
	for _, piece := range p {
		text.WriteString(piece.Value)
	}
	return plainText(text.String())
}
