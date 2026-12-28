package web_search

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	freeRequestLimit = 8 * time.Second
	freeSearchBudget = 20 * time.Second
	maxNaverResponse = 4 << 20
	maxAPIResponse   = 2 << 20
	maxExcerptBytes  = 400
	browserAgent     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
)

var errNoResults = errors.New("no results")

func fetch(ctx context.Context, address string, header http.Header, limit int64) ([]byte, http.Header, error) {
	ctx, cancel := context.WithTimeout(ctx, freeRequestLimit)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, err
	}
	for name, values := range header {
		request.Header[name] = values
	}
	if request.Header.Get("User-Agent") == "" {
		request.Header.Set("User-Agent", "whale")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		wait := retryAfter(response.Header)
		if reset, err := strconv.ParseInt(response.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
			wait = max(wait, time.Until(time.Unix(reset, 0)))
		}
		return nil, response.Header, refusal{reason: response.Status, wait: wait}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, response.Header, err
	}
	if int64(len(body)) > limit {
		return nil, response.Header, fmt.Errorf("response is larger than %d bytes", limit)
	}
	return body, response.Header, nil
}

func clean(text string) string {
	return strings.Join(strings.Fields(html.UnescapeString(stripTags(text))), " ")
}

func stripTags(text string) string {
	var stripped strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '<' || i+1 >= len(text) {
			stripped.WriteByte(text[i])
			i++
			continue
		}
		next := text[i+1]
		if next != '/' && next != '!' && next != '?' && (next < 'A' || next > 'Z') && (next < 'a' || next > 'z') {
			stripped.WriteByte('<')
			i++
			continue
		}
		end, quote := i+1, byte(0)
		for end < len(text) {
			letter := text[end]
			if quote != 0 {
				if letter == quote {
					quote = 0
				}
			} else if letter == '"' || letter == '\'' {
				quote = letter
			} else if letter == '>' {
				end++
				break
			}
			end++
		}
		if end <= len(text) && end > i+1 && text[end-1] == '>' {
			i = end
			continue
		}
		stripped.WriteByte('<')
		i++
	}
	return stripped.String()
}

func limited(sources []source, maxResults int) []source {
	if maxResults > 0 && len(sources) > maxResults {
		return sources[:maxResults]
	}
	return sources
}

func providerLimit(maxResults, ceiling int) int {
	if maxResults <= 0 {
		return defaultMaxResults
	}
	return min(maxResults, ceiling)
}

func answerSources(sources []source, maxResults int) (answer, error) {
	sources = limited(sources, maxResults)
	if len(sources) == 0 {
		return answer{}, errNoResults
	}
	return answer{sources: sources}, nil
}

type naverBootstrap struct {
	Meta struct {
		BlockID string `json:"blockId"`
	} `json:"meta"`
	Data struct {
		State struct {
			Items []jsontext.Value `json:"items"`
		} `json:"state"`
	} `json:"data"`
}

type naverItem struct {
	Href     string `json:"href"`
	Title    string `json:"title"`
	BodyText string `json:"bodyText"`
}

func searchNaver(ctx context.Context, endpoint string, text query, maxResults int) (answer, error) {
	address := endpoint + "?" + url.Values{"query": {string(text)}}.Encode()
	header := http.Header{
		"User-Agent":      {browserAgent},
		"Accept":          {"text/html,application/xhtml+xml"},
		"Accept-Language": {"ko-KR,ko;q=0.9,en;q=0.8"},
	}
	body, _, err := fetch(ctx, address, header, maxNaverResponse)
	if err != nil {
		return answer{}, err
	}
	var sources []source
	seen := map[string]bool{}
	rest := string(body)
scan:
	for {
		at := strings.Index(rest, "e.bootstrap(document.getElementById(")
		if at < 0 {
			break
		}
		rest = rest[at+len("e.bootstrap(document.getElementById("):]
		start := strings.Index(rest, ",{")
		if start < 0 {
			break
		}
		dec := jsontext.NewDecoder(strings.NewReader(rest[start+1:]))
		var boot naverBootstrap
		if err := json.UnmarshalDecode(dec, &boot); err != nil || !strings.HasPrefix(boot.Meta.BlockID, "web/") {
			continue
		}
		for _, raw := range boot.Data.State.Items {
			var item naverItem
			if err := json.Unmarshal(raw, &item); err != nil || item.Href == "" || item.Title == "" || seen[item.Href] {
				continue
			}
			seen[item.Href] = true
			sources = append(sources, source{URL: item.Href, Title: clean(item.Title), Excerpts: []string{clean(item.BodyText)}})
			if maxResults > 0 && len(sources) >= maxResults {
				break scan
			}
		}
	}
	return answerSources(sources, maxResults)
}

type mwmblResult struct {
	URL   string `json:"url"`
	Title []struct {
		Value string `json:"value"`
	} `json:"title"`
	Extract []struct {
		Value string `json:"value"`
	} `json:"extract"`
}

func searchMwmbl(ctx context.Context, endpoint string, text query, maxResults int) (answer, error) {
	address := endpoint + "?" + url.Values{"s": {string(text)}}.Encode()
	body, _, err := fetch(ctx, address, nil, maxAPIResponse)
	if err != nil {
		return answer{}, err
	}
	var found []mwmblResult
	if err := json.Unmarshal(body, &found); err != nil {
		return answer{}, fmt.Errorf("unexpected answer: %w", err)
	}
	var sources []source
	for _, result := range found {
		if result.URL == "" {
			continue
		}
		var title, excerpt strings.Builder
		for _, part := range result.Title {
			title.WriteString(part.Value)
		}
		for _, part := range result.Extract {
			excerpt.WriteString(part.Value)
		}
		sources = append(sources, source{URL: result.URL, Title: clean(title.String()), Excerpts: []string{clean(excerpt.String())}})
		if maxResults > 0 && len(sources) >= maxResults {
			break
		}
	}
	return answerSources(sources, maxResults)
}

func containsHangul(text string) bool {
	for _, letter := range text {
		if unicode.Is(unicode.Hangul, letter) {
			return true
		}
	}
	return false
}

func wikipediaEndpoint(text query) string {
	host := "en.wikipedia.org"
	if containsHangul(string(text)) {
		host = "ko.wikipedia.org"
	}
	return "https://" + host + "/w/api.php"
}

func searchWikipedia(ctx context.Context, endpoint string, text query, maxResults int) (answer, error) {
	limit := providerLimit(maxResults, 50)
	values := url.Values{
		"action": {"query"}, "list": {"search"}, "srsearch": {string(text)},
		"format": {"json"}, "srlimit": {strconv.Itoa(limit)}, "srprop": {"snippet|timestamp"},
	}
	body, _, err := fetch(ctx, endpoint+"?"+values.Encode(), nil, maxAPIResponse)
	if err != nil {
		return answer{}, err
	}
	var result struct {
		Query struct {
			Search []struct {
				Title     string `json:"title"`
				Snippet   string `json:"snippet"`
				Timestamp string `json:"timestamp"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return answer{}, fmt.Errorf("unexpected answer: %w", err)
	}
	parsed, _ := url.Parse(endpoint)
	base := strings.TrimSuffix(endpoint, parsed.Path)
	var sources []source
	for _, item := range result.Query.Search {
		date := item.Timestamp
		if len(date) >= 10 {
			date = date[:10]
		}
		page := strings.ReplaceAll(item.Title, " ", "_")
		sources = append(sources, source{
			URL: base + "/wiki/" + url.PathEscape(page), Title: item.Title,
			PublishDate: date, Excerpts: []string{clean(item.Snippet)},
		})
	}
	return answerSources(sources, maxResults)
}

func searchHackerNews(ctx context.Context, endpoint string, text query, maxResults int) (answer, error) {
	limit := providerLimit(maxResults, 50)
	values := url.Values{"query": {string(text)}, "tags": {"story"}, "hitsPerPage": {strconv.Itoa(limit)}}
	body, _, err := fetch(ctx, endpoint+"?"+values.Encode(), nil, maxAPIResponse)
	if err != nil {
		return answer{}, err
	}
	var result struct {
		Hits []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			ObjectID    string `json:"objectID"`
			CreatedAt   string `json:"created_at"`
			Points      int    `json:"points"`
			NumComments int    `json:"num_comments"`
			StoryText   string `json:"story_text"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return answer{}, fmt.Errorf("unexpected answer: %w", err)
	}
	var sources []source
	for _, hit := range result.Hits {
		if hit.Title == "" {
			continue
		}
		address := hit.URL
		if address == "" {
			address = "https://news.ycombinator.com/item?id=" + hit.ObjectID
		}
		excerpt := fmt.Sprintf("%d points · %d comments", hit.Points, hit.NumComments)
		if story := clean(hit.StoryText); story != "" {
			excerpt += " — " + story
		}
		date := hit.CreatedAt
		if len(date) >= 10 {
			date = date[:10]
		}
		sources = append(sources, source{URL: address, Title: hit.Title, PublishDate: date, Excerpts: []string{excerpt}})
		if len(sources) >= limit {
			break
		}
	}
	return answerSources(sources, maxResults)
}

func searchStackExchange(ctx context.Context, endpoint string, text query, maxResults int) (answer, time.Duration, error) {
	limit := providerLimit(maxResults, 100)
	values := url.Values{
		"order": {"desc"}, "sort": {"relevance"}, "q": {string(text)},
		"site": {"stackoverflow"}, "pagesize": {strconv.Itoa(limit)}, "filter": {"withbody"},
	}
	body, _, err := fetch(ctx, endpoint+"?"+values.Encode(), nil, maxAPIResponse)
	if err != nil {
		return answer{}, 0, err
	}
	var result struct {
		Items []struct {
			Title        string `json:"title"`
			Link         string `json:"link"`
			CreationDate int64  `json:"creation_date"`
			Body         string `json:"body"`
			Score        int    `json:"score"`
			AnswerCount  int    `json:"answer_count"`
		} `json:"items"`
		Backoff      int64  `json:"backoff"`
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return answer{}, 0, fmt.Errorf("unexpected answer: %w", err)
	}
	if result.ErrorMessage != "" {
		return answer{}, 0, errors.New(result.ErrorMessage)
	}
	wait := time.Duration(result.Backoff) * time.Second
	var sources []source
	for _, item := range result.Items {
		if item.Title == "" || item.Link == "" {
			continue
		}
		excerpt := shorten(clean(item.Body), maxExcerptBytes)
		if summary := fmt.Sprintf("%d votes · %d answers", item.Score, item.AnswerCount); excerpt == "" {
			excerpt = summary
		} else {
			excerpt += " — " + summary
		}
		sources = append(sources, source{
			URL: item.Link, Title: clean(item.Title),
			PublishDate: time.Unix(item.CreationDate, 0).UTC().Format("2006-01-02"),
			Excerpts:    []string{excerpt},
		})
		if len(sources) >= limit {
			break
		}
	}
	found, err := answerSources(sources, maxResults)
	return found, wait, err
}

func searchGitHub(ctx context.Context, endpoint string, text query, maxResults int) (answer, error) {
	limit := providerLimit(maxResults, 100)
	values := url.Values{"q": {string(text)}, "per_page": {strconv.Itoa(limit)}}
	header := http.Header{"Accept": {"application/vnd.github+json"}, "X-GitHub-Api-Version": {"2022-11-28"}}
	body, _, err := fetch(ctx, endpoint+"?"+values.Encode(), header, maxAPIResponse)
	if err != nil {
		return answer{}, err
	}
	var result struct {
		Items []struct {
			FullName        string `json:"full_name"`
			HTMLURL         string `json:"html_url"`
			Description     string `json:"description"`
			UpdatedAt       string `json:"updated_at"`
			StargazersCount int    `json:"stargazers_count"`
			Language        string `json:"language"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return answer{}, fmt.Errorf("unexpected answer: %w", err)
	}
	var sources []source
	for _, item := range result.Items {
		if item.FullName == "" || item.HTMLURL == "" {
			continue
		}
		summary := fmt.Sprintf("★ %d", item.StargazersCount)
		if item.Language != "" {
			summary = item.Language + " · " + summary
		}
		excerpt := clean(item.Description)
		if excerpt == "" {
			excerpt = summary
		} else {
			excerpt += " — " + summary
		}
		date := item.UpdatedAt
		if len(date) >= 10 {
			date = date[:10]
		}
		sources = append(sources, source{URL: item.HTMLURL, Title: item.FullName, PublishDate: date, Excerpts: []string{excerpt}})
		if len(sources) >= limit {
			break
		}
	}
	return answerSources(sources, maxResults)
}
