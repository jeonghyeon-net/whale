package web_search

import (
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func serviceAnswering(t *testing.T, name string, handler http.HandlerFunc) *Service {
	t.Helper()
	services := DefaultServices()
	index := slices.IndexFunc(services, func(one *Service) bool { return one.Name == name })
	services[index].URL = serve(t, name, handler).URL
	return services[index]
}

func TestFreeServicesAreUnderstood(t *testing.T) {
	naver := `<script>e.bootstrap(document.getElementById("a"),{"meta":{"blockId":"web/x"},"data":{"state":{"items":[{"href":"https://a.kr","title":"A <mark>b</mark>","bodyText":"c &quot;d&quot;"}]}}});</script>` +
		`<script>e.bootstrap(document.getElementById("b"),{"meta":{"blockId":"ads/x"},"data":{"state":{"items":[{"href":"https://ad.kr","title":"Ad"}]}}});</script>`
	for _, one := range []struct{ name, body, want string }{
		{"Naver", naver, `1. [A b](https://a.kr) — c "d"`},
		{"Mwmbl", `[{"url":"https://go.dev","title":[{"value":"The "},{"value":"Go"}],"extract":[{"value":"fast"}]}]`, "1. [The Go](https://go.dev) — fast"},
		{"Wikipedia", `{"query":{"search":[{"title":"Go (game)","snippet":"<span class=\"x\">Go</span> is old","timestamp":"2026-12-01T00:00:00Z"}]}}`, "/wiki/Go_%28game%29) (2026-12-01) — Go is old"},
		{"Hacker News", `{"hits":[{"title":"Ask [HN]","objectID":"2","created_at":"2026-12-01T12:00:00Z","points":10,"num_comments":3}]}`, `1. [Ask \[HN\]](https://news.ycombinator.com/item?id=2) (2026-12-01) — 10 points, 3 comments.`},
		{"Stack Overflow", `{"items":[{"title":"a &amp; b","link":"https://so/1","creation_date":86400,"body":"<p>ch &lt;- v</p>","score":4,"answer_count":2}]}`, "1. [a & b](https://so/1) (1970-01-02) — 4 votes, 2 answers. ch <- v"},
		{"GitHub", `{"items":[{"full_name":"a/b","html_url":"https://github.com/a/b","updated_at":"2026-12-01T00:00:00Z","stargazers_count":7,"language":"Go"}]}`, "1. [a/b](https://github.com/a/b) (2026-12-01) — 7 stars. Go"},
	} {
		wantContains(t, mustRun(t, oneQuery, serviceAnswering(t, one.name, respond(200, "", one.body))), one.want)
	}
}

func TestAServiceThatFindsNothingIsFollowedByTheNext(t *testing.T) {
	empty := serviceAnswering(t, "Mwmbl", respond(200, "", `[{"url":"javascript:x"}]`))
	wantContains(t, mustRun(t, oneQuery, empty, serve(t, "good", find(`{"results": [{"url": "https://a"}]}`))), "https://a")
	if empty.isResting() {
		t.Fatal("a service that found nothing is treated as broken")
	}
}

func TestServicesAreLeftAloneAsLongAsTheyAsk(t *testing.T) {
	var calls atomic.Int32
	service := serviceAnswering(t, "Stack Overflow", func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		respond(200, "", `{"backoff":30,"items":[{"title":"a","link":"https://so/1"}]}`)(writer, request)
	})
	mustRun(t, oneQuery, service)
	wantContains(t, mustFail(t, oneQuery, service), "the next one can be asked in 30s")
	if calls.Load() != 1 {
		t.Fatalf("it was asked %d times", calls.Load())
	}
	limited := serviceAnswering(t, "GitHub", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-RateLimit-Reset", "9999999999")
		respond(403, "", "")(writer, request)
	})
	wantContains(t, mustFail(t, oneQuery, limited), "403")
	if limited.refusals.remaining() < time.Hour {
		t.Fatal("the reset time was ignored")
	}
}

func TestWikipediaIsAskedInTheLanguageOfTheQuery(t *testing.T) {
	for text, want := range map[query]string{"서울": "ko", "東京タワー": "ja", "北京": "zh", "Seoul": "en"} {
		wantText(t, wikipediaLanguage(text), want)
	}
}
