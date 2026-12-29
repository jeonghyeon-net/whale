package web_search

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

const excerptBytes = 400

type stackOverflowAnswer struct {
	Items []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Created int64  `json:"creation_date"`
		Body    string `json:"body"`
		Score   int    `json:"score"`
		Answers int    `json:"answer_count"`
	} `json:"items"`
	BackoffSeconds int64 `json:"backoff"`
}

func searchStackOverflow(ctx context.Context, service *Service, text query, count int) (answer, error) {
	result, err := fetchJSON[stackOverflowAnswer](ctx, service, {
		"order": {"desc"}, "sort": {"relevance"}, "site": {"stackoverflow"}, "filter": {"withbody"},
		"q": {string(text)}, "pagesize": {strconv.Itoa(count)},
	})
	found := answer{wait: time.Duration(result.BackoffSeconds) * time.Second}
	for _, asked := range result.Items {
		excerpt := fmt.Sprintf("%d votes, %d answers. %s", asked.Score, asked.Answers, shorten(plainText(asked.Body), excerptBytes))
		created := time.Unix(asked.Created, 0).UTC().Format(time.DateOnly)
		found.sources = append(found.sources, {URL: asked.Link, Title: plainText(asked.Title), PublishDate: created, Excerpts: {excerpt}})
	}
	return found, err
}
