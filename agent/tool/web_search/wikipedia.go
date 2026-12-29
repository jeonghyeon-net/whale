package web_search

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

type wikipediaAnswer struct {
	Query struct {
		Search []wikipediaPage `json:"search"`
	} `json:"query"`
}

type wikipediaPage struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	Changed string `json:"timestamp"`
}

func searchWikipedia(ctx context.Context, service *Service, text query, count int) (answer, error) {
	site := &Service{URL: strings.Replace(service.URL, "://en.", "://"+wikipediaLanguage(text)+".", 1)}
	result, err := fetchJSON[wikipediaAnswer](ctx, site, {
		"action": {"query"}, "list": {"search"}, "format": {"json"},
		"srsearch": {string(text)}, "srlimit": {strconv.Itoa(count)}, "srprop": {"snippet|timestamp"},
	})
	pages := strings.TrimSuffix(site.URL, "/w/api.php") + "/wiki/"
	var found answer
	for _, page := range result.Query.Search {
		address := pages + url.PathEscape(strings.ReplaceAll(page.Title, " ", "_"))
		found.sources = append(found.sources, {URL: address, Title: page.Title, PublishDate: day(page.Changed), Excerpts: {plainText(page.Snippet)}})
	}
	return found, err
}

func wikipediaLanguage(text query) string {
	has := func(letters *unicode.RangeTable) bool {
		return strings.ContainsFunc(string(text), func(letter rune) bool { return unicode.Is(letters, letter) })
	}
	switch {
	case has(unicode.Hangul):
		return "ko"
	case has(unicode.Hiragana), has(unicode.Katakana):
		return "ja"
	case has(unicode.Han):
		return "zh"
	}
	return "en"
}
