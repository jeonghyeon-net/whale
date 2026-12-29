package web_search

import (
	"context"
	"fmt"
	"strconv"
)

type gitHubAnswer struct {
	Items []struct {
		Name        string `json:"full_name"`
		URL         string `json:"html_url"`
		Description string `json:"description"`
		Updated     string `json:"updated_at"`
		Stars       int    `json:"stargazers_count"`
		Language    string `json:"language"`
	} `json:"items"`
}

func searchGitHub(ctx context.Context, service *Service, text query, count int) (answer, error) {
	result, err := fetchJSON[gitHubAnswer](ctx, service, {"q": {string(text)}, "per_page": {strconv.Itoa(count)}})
	var found answer
	for _, repository := range result.Items {
		excerpt := oneLine(fmt.Sprintf("%d stars. %s %s", repository.Stars, repository.Language, repository.Description))
		found.sources = append(found.sources, {URL: repository.URL, Title: repository.Name, PublishDate: day(repository.Updated), Excerpts: {excerpt}})
	}
	return found, err
}
