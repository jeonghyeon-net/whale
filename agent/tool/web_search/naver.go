package web_search

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
)

const naverBlock = "e.bootstrap(document.getElementById("

type naverPage struct {
	Meta struct {
		Block string `json:"blockId"`
	} `json:"meta"`
	Data struct {
		State naverState `json:"state"`
	} `json:"data"`
}

type naverState struct {
	Items jsontext.Value `json:"items"`
}

type naverItem struct {
	Address string `json:"href"`
	Title   string `json:"title"`
	Text    string `json:"bodyText"`
}

func searchNaver(ctx context.Context, service *Service, text query, _ int) (answer, error) {
	page, err := service.fetch(ctx, {"query": {string(text)}})
	var found answer
	for _, block := range strings.Split(string(page), naverBlock)[1:] {
		found.sources = append(found.sources, naverSources(block)...)
	}
	return found, err
}

func naverSources(block string) []source {
	_, encoded, _ := strings.Cut(block, ",")
	var page naverPage
	var items []naverItem
	err := json.UnmarshalDecode(jsontext.NewDecoder(strings.NewReader(encoded)), &page)
	if err != nil || !strings.HasPrefix(page.Meta.Block, "web/") || json.Unmarshal(page.Data.State.Items, &items) != nil {
		return nil
	}
	var found []source
	for _, item := range items {
		found = append(found, {URL: item.Address, Title: plainText(item.Title), Excerpts: {plainText(item.Text)}})
	}
	return found
}
