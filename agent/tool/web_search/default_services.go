package web_search

func DefaultServices() []*Service {
	return {
		{Name: "Naver", URL: "https://search.naver.com/search.naver", find: searchNaver},
		{Name: "Mwmbl", URL: "https://api.mwmbl.org/search/", find: searchMwmbl},
		{Name: "Wikipedia", URL: "https://en.wikipedia.org/w/api.php", find: searchWikipedia},
		{Name: "Hacker News", URL: "https://hn.algolia.com/api/v1/search", find: searchHackerNews},
		{Name: "Stack Overflow", URL: "https://api.stackexchange.com/2.3/search/advanced", find: searchStackOverflow},
		{Name: "GitHub", URL: "https://api.github.com/search/repositories", find: searchGitHub},
	}
}
