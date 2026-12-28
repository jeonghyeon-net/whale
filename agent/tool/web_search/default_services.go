package web_search

import "context"

func DefaultServices() []*Service {
	return []*Service{
		naver(),
		mwmbl(),
		wikipedia(),
		hackerNews(),
		stackExchange(),
		github(),
	}
}

func builtin(name, endpoint string, search func(context.Context, string, query, int) (answer, error)) *Service {
	service := &Service{Name: name, URL: endpoint}
	service.find = func(ctx context.Context, text query, maxResults int) (answer, error) {
		return search(ctx, service.URL, text, maxResults)
	}
	return service
}

func naver() *Service {
	return builtin("Naver", "https://search.naver.com/search.naver", searchNaver)
}

func mwmbl() *Service {
	return builtin("Mwmbl", "https://api.mwmbl.org/search/", searchMwmbl)
}

func wikipedia() *Service {
	service := &Service{Name: "Wikipedia"}
	service.find = func(ctx context.Context, text query, maxResults int) (answer, error) {
		endpoint := service.URL
		if endpoint == "" {
			endpoint = wikipediaEndpoint(text)
		}
		return searchWikipedia(ctx, endpoint, text, maxResults)
	}
	return service
}

func hackerNews() *Service {
	return builtin("Hacker News", "https://hn.algolia.com/api/v1/search", searchHackerNews)
}

func stackExchange() *Service {
	service := &Service{Name: "Stack Overflow", URL: "https://api.stackexchange.com/2.3/search/advanced"}
	service.find = func(ctx context.Context, text query, maxResults int) (answer, error) {
		found, wait, err := searchStackExchange(ctx, service.URL, text, maxResults)
		if wait > 0 {
			service.refusals.add(wait)
		}
		return found, err
	}
	return service
}

func github() *Service {
	return builtin("GitHub", "https://api.github.com/search/repositories", searchGitHub)
}
