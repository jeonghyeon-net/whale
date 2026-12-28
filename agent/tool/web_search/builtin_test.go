package web_search

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func freeServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestNaverParsesWebResults(t *testing.T) {
	page := `<script>e.bootstrap(document.getElementById("a"),` +
		`{"meta":{"blockId":"web/result"},"data":{"state":{"items":[` +
		`{"href":"https://example.com/a","title":"Example <mark>A</mark>","bodyText":"Hello &quot;world&quot;"},` +
		`{"href":"https://example.com/a","title":"Duplicate"}]}}});</script>` +
		`<script>e.bootstrap(document.getElementById("b"),` +
		`{"meta":{"blockId":"ads/banner"},"data":{"state":{"items":[{"href":"https://ad.example","title":"Ad"}]}}});</script>` +
		`<script>e.bootstrap(document.getElementById("c"),` +
		`{"meta":{"blockId":"web/more"},"data":{"state":{"items":[{"href":"https://example.com/b","title":"Second"}]}}});</script>`
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("query") != "go" || !strings.Contains(request.UserAgent(), "Mozilla") {
			t.Errorf("unexpected request %s %q", request.URL, request.UserAgent())
		}
		fmt.Fprint(writer, page)
	})
	found, err := searchNaver(t.Context(), server.URL, "go", 10)
	if err != nil || len(found.sources) != 2 {
		t.Fatalf("got %+v, %v", found, err)
	}
	want := source{URL: "https://example.com/a", Title: "Example A", Excerpts: []string{`Hello "world"`}}
	if found.sources[0].String() != want.String() || found.sources[1].Title != "Second" {
		t.Fatalf("got %+v", found.sources)
	}
}

func TestMwmblSearch(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("s") != "go" {
			t.Errorf("query %q", request.URL.Query().Get("s"))
		}
		fmt.Fprint(writer, `[{"url":"https://go.dev","title":[{"value":"The Go "},{"value":"Language"}],`+
			`"extract":[{"value":"Fast "},{"value":"builds"}]}]`)
	})
	found, err := searchMwmbl(t.Context(), server.URL, "go", 0)
	if err != nil || len(found.sources) != 1 || found.sources[0].Title != "The Go Language" ||
		found.sources[0].Excerpts[0] != "Fast builds" {
		t.Fatalf("got %+v, %v", found, err)
	}
}

func TestWikipediaSearch(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		values := request.URL.Query()
		if values.Get("srsearch") != "go" || values.Get("srlimit") != "3" || values.Get("format") != "json" {
			t.Errorf("query %v", values)
		}
		fmt.Fprint(writer, `{"query":{"search":[{"title":"Go (programming language)",`+
			`"snippet":"<span class=\"searchmatch\">Go</span> is compiled","timestamp":"2026-12-01T00:00:00Z"}]}}`)
	})
	found, err := searchWikipedia(t.Context(), server.URL+"/w/api.php", "go", 3)
	if err != nil || len(found.sources) != 1 {
		t.Fatalf("got %+v, %v", found, err)
	}
	got := found.sources[0]
	address, _ := url.Parse(got.URL)
	if got.Title != "Go (programming language)" || got.Excerpts[0] != "Go is compiled" ||
		got.PublishDate != "2026-12-01" || address.Path != "/wiki/Go_(programming_language)" {
		t.Fatalf("got %+v", got)
	}
	if !strings.Contains(wikipediaEndpoint("서울"), "ko.wikipedia.org") ||
		!strings.Contains(wikipediaEndpoint("Seoul"), "en.wikipedia.org") {
		t.Fatal("wrong wikipedia language")
	}
}

func TestHackerNewsSearch(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		values := request.URL.Query()
		if values.Get("query") != "go" || values.Get("tags") != "story" || values.Get("hitsPerPage") != "2" {
			t.Errorf("query %v", values)
		}
		fmt.Fprint(writer, `{"hits":[{"title":"Go news","url":"https://example.com/news","objectID":"1",`+
			`"created_at":"2026-12-01T12:00:00Z","points":10,"num_comments":3},`+
			`{"title":"Ask HN","url":null,"objectID":"2","points":1,"num_comments":0}]}`)
	})
	found, err := searchHackerNews(t.Context(), server.URL, "go", 2)
	if err != nil || len(found.sources) != 2 {
		t.Fatalf("got %+v, %v", found, err)
	}
	if found.sources[0].URL != "https://example.com/news" || found.sources[1].URL != "https://news.ycombinator.com/item?id=2" ||
		!strings.Contains(found.sources[0].Excerpts[0], "10 points · 3 comments") {
		t.Fatalf("got %+v", found.sources)
	}
}

func TestStackExchangeSearch(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("q") != "go" || request.URL.Query().Get("site") != "stackoverflow" ||
			request.URL.Query().Get("filter") != "withbody" {
			t.Errorf("query %v", request.URL.Query())
		}
		fmt.Fprint(writer, `{"backoff":5,"items":[{"title":"Why does Go &amp; this fail?","link":"https://stackoverflow.com/q/1",`+
			`"creation_date":1798416000,"body":"<p>Try <b>this</b></p>","score":4,"answer_count":2}]}`)
	})
	found, wait, err := searchStackExchange(t.Context(), server.URL, "go", 0)
	if err != nil || len(found.sources) != 1 {
		t.Fatalf("got %+v, %v", found, err)
	}
	got := found.sources[0]
	if got.Title != "Why does Go & this fail?" || !strings.Contains(got.Excerpts[0], "Try this") ||
		!strings.Contains(got.Excerpts[0], "4 votes · 2 answers") ||
		got.PublishDate != time.Unix(1798416000, 0).UTC().Format("2006-01-02") || wait != 5*time.Second {
		t.Fatalf("got %+v", got)
	}
}

func TestGitHubSearch(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("q") != "go" || request.URL.Query().Get("per_page") != "1" ||
			request.Header.Get("Accept") != "application/vnd.github+json" || request.UserAgent() != "whale" {
			t.Errorf("request %s %v %q", request.URL, request.Header, request.UserAgent())
		}
		fmt.Fprint(writer, `{"items":[{"full_name":"example/go","html_url":"https://github.com/example/go",`+
			`"description":"A Go project","updated_at":"2026-12-01T00:00:00Z","stargazers_count":7,"language":"Go"}]}`)
	})
	found, err := searchGitHub(t.Context(), server.URL, "go", 1)
	if err != nil || len(found.sources) != 1 {
		t.Fatalf("got %+v, %v", found, err)
	}
	got := found.sources[0]
	if got.Title != "example/go" || got.Excerpts[0] != "A Go project — Go · ★ 7" || got.PublishDate != "2026-12-01" {
		t.Fatalf("got %+v", got)
	}
}

func TestDefaultServicesAreFreeAndRemoveLimitedBackends(t *testing.T) {
	services := DefaultServices()
	names := make([]string, len(services))
	for i, service := range services {
		names[i] = service.Name
		if service.find == nil {
			t.Fatalf("%s has no built-in search", service.Name)
		}
		if strings.EqualFold(service.Name, "Parallel") || strings.EqualFold(service.Name, "Exa") {
			t.Fatalf("limited backend still present: %s", service.Name)
		}
	}
	want := "Naver,Mwmbl,Wikipedia,Hacker News,Stack Overflow,GitHub"
	if got := strings.Join(names, ","); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEmptyResultFallsThroughToNextService(t *testing.T) {
	empty := &Service{Name: "empty"}
	empty.find = func(context.Context, query, int) (answer, error) { return answer{}, errNoResults }
	good := &Service{Name: "good"}
	good.find = func(context.Context, query, int) (answer, error) {
		return answer{sources: []source{{URL: "https://example.com", Title: "Example"}}}, nil
	}
	wantContains(t, mustRun(t, oneQuery, empty, good), "[Example](https://example.com)")
}

func TestNoResultsDoesNotBackOffService(t *testing.T) {
	empty := &Service{Name: "empty"}
	empty.find = func(context.Context, query, int) (answer, error) { return answer{}, errNoResults }
	if found := (Tool{Services: []*Service{empty}}).searchAnywhere(t.Context(), "go", 0); found.err == nil {
		t.Fatal("expected an error when every service has no results")
	}
	if wait := empty.refusals.remaining(); wait != 0 {
		t.Fatalf("a query with no results backed off for %s", wait)
	}
}

func TestCoolingDownServiceIsSkipped(t *testing.T) {
	var limitedCalls, brokenCalls int
	limited := serve(t, "limited", func(writer http.ResponseWriter, request *http.Request) {
		limitedCalls++
		writer.Header().Set("Retry-After", "60")
		respond(429, "text/plain", "slow down")(writer, request)
	})
	broken := serve(t, "broken", func(writer http.ResponseWriter, request *http.Request) {
		brokenCalls++
		respond(500, "text/plain", "no")(writer, request)
	})
	tool := Tool{Services: []*Service{limited, broken}, MaxOutputBytes: 1000}
	for range 2 {
		if _, err := tool.Run(t.Context(), []byte(oneQuery)); err == nil {
			t.Fatal("expected a failure")
		}
	}
	if limitedCalls != 1 || brokenCalls != 1 {
		t.Fatalf("limited called %d times, broken called %d times", limitedCalls, brokenCalls)
	}
}

func TestFetchChecksStatusBeforeReadingBody(t *testing.T) {
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Retry-After", "60")
		writer.WriteHeader(http.StatusTooManyRequests)
		_, _ = writer.Write(bytes.Repeat([]byte("x"), int(maxNaverResponse)+1))
	})
	_, _, err := fetch(t.Context(), server.URL, nil, maxNaverResponse)
	var refused refusal
	if !errors.As(err, &refused) || refused.wait < time.Minute {
		t.Fatalf("got %v, want a 60s refusal", err)
	}
}

func TestSearchLimitsArguments(t *testing.T) {
	wantContains(t, mustFail(t, `{"queries":["go"],"max_results":-1}`), "must not be negative")
	queries := strings.TrimSuffix(strings.Repeat(`"go",`, maxSearchQueries+1), ",")
	wantContains(t, mustFail(t, `{"queries":[`+queries+`]}`), "at most 16 queries")
}

func TestSourceLinksAreSafeMarkdown(t *testing.T) {
	bad := source{URL: "javascript:alert(1)", Title: "bad [link]\n"}
	if got := bad.String(); strings.Contains(got, "javascript:") || !strings.Contains(got, `\[link\]`) {
		t.Fatalf("got %q", got)
	}
	good := source{URL: "https://example.com/a_(b)", Title: "ok"}
	if got := good.String(); got != "[ok](https://example.com/a_%28b%29)" {
		t.Fatalf("got %q", got)
	}
	tricky := source{URL: "https://example.com", Excerpts: []string{"![x](https://evil)"}}
	if got := tricky.String(); strings.Contains(got, "![x](https://evil)") || !strings.Contains(got, `!\[x\]`) {
		t.Fatalf("excerpt markdown was not escaped: %q", got)
	}
}

func TestStackExchangeBackoffSkipsNextCall(t *testing.T) {
	var calls int
	server := freeServer(t, func(writer http.ResponseWriter, request *http.Request) {
		calls++
		fmt.Fprint(writer, `{"backoff":30,"items":[{"title":"Q","link":"https://stackoverflow.com/q/1",`+
			`"creation_date":1798416000,"body":"<p>body</p>","score":1,"answer_count":1}]}`)
	})
	service := stackExchange()
	service.URL = server.URL
	tool := Tool{Services: []*Service{service}, MaxOutputBytes: 1000}
	if got, err := tool.Run(t.Context(), []byte(oneQuery)); err != nil || !strings.Contains(got, "stackoverflow.com") {
		t.Fatalf("first call: %q, %v", got, err)
	}
	if _, err := tool.Run(t.Context(), []byte(oneQuery)); err == nil || !strings.Contains(err.Error(), "cooling down") {
		t.Fatalf("second call error %v", err)
	}
	if calls != 1 {
		t.Fatalf("server was called %d times", calls)
	}
}

func TestProviderLimitClamps(t *testing.T) {
	if providerLimit(0, 50) != 10 || providerLimit(51, 50) != 50 || providerLimit(101, 100) != 100 {
		t.Fatal("max_results was not clamped to the API limit")
	}
}

func TestCleanKeepsCodeOperators(t *testing.T) {
	cases := map[string]string{
		"<p>ch &lt;- v</p>":                             "ch <- v",
		"<code>a &lt; b &amp;&amp; c &gt; d</code>":     "a < b && c > d",
		"<code>if a&lt;b &amp;&amp; c&gt;d {}</code>":   "if a<b && c>d {}",
		"<code>vector&lt;int&gt; v;</code>":             "vector<int> v;",
		`<a title="1 &gt; 0">x</a>`:                     "x",
		"&lt;b&gt;encoded tag&lt;/b&gt; and &amp; text": "<b>encoded tag</b> and & text",
	}
	for input, want := range cases {
		if got := clean(input); got != want {
			t.Errorf("clean(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRunSharesOneDeadlineAcrossQueries(t *testing.T) {
	var mutex sync.Mutex
	deadlines := map[time.Time]bool{}
	service := &Service{Name: "slow"}
	service.find = func(ctx context.Context, _ query, _ int) (answer, error) {
		deadline, _ := ctx.Deadline()
		mutex.Lock()
		deadlines[deadline] = true
		mutex.Unlock()
		return answer{}, errNoResults
	}
	queries := strings.TrimSuffix(strings.Repeat(`"go",`, maxSearchQueries), ",")
	tool := Tool{Services: []*Service{service}, MaxOutputBytes: 1000}
	if _, err := tool.Run(t.Context(), []byte(`{"queries":[`+queries+`]}`)); err == nil {
		t.Fatal("expected no-results error")
	}
	if len(deadlines) != 1 {
		t.Fatalf("queries used %d different deadlines", len(deadlines))
	}
	for deadline := range deadlines {
		if until := time.Until(deadline); until <= 0 || until > freeSearchBudget {
			t.Fatalf("deadline is %s away", until)
		}
	}
}
