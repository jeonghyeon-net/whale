package web_search

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"
)

type hackerNewsAnswer struct {
	Hits []struct {
		Title    string `json:"title"`
		URL      string `json:"url"`
		ID       string `json:"objectID"`
		Created  string `json:"created_at"`
		Points   int    `json:"points"`
		Comments int    `json:"num_comments"`
		Text     string `json:"story_text"`
	} `json:"hits"`
}

func searchHackerNews(ctx context.Context, service *Service, text query, count int) (answer, error) {
	result, err := fetchJSON[hackerNewsAnswer](ctx, service, {"query": {string(text)}, "tags": {"story"}, "hitsPerPage": {strconv.Itoa(count)}})
	var found answer
	for _, story := range result.Hits {
		address := cmp.Or(story.URL, "https://news.ycombinator.com/item?id="+story.ID)
		excerpt := strings.TrimSpace(fmt.Sprintf("%d points, %d comments. %s", story.Points, story.Comments, plainText(story.Text)))
		found.sources = append(found.sources, {URL: address, Title: story.Title, PublishDate: day(story.Created), Excerpts: {excerpt}})
	}
	return found, err
}
