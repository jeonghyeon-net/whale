package web_search

func DefaultServices() []*Service {
	return {parallel(), exa()}
}

func parallel() *Service {
	return &Service{
		Name:      "Parallel",
		URL:       "https://search.parallel.ai/mcp",
		KeyHeader: "x-api-key",
		Tool:      "web_search",
		Arguments: {"objective": ArgumentQuery, "search_queries": ArgumentQueryList, "session_id": ArgumentSession},
	}
}

func exa() *Service {
	return &Service{
		Name:      "Exa",
		URL:       "https://mcp.exa.ai/mcp",
		KeyHeader: "x-api-key",
		Tool:      "web_search_exa",
		Arguments: {"query": ArgumentQuery, "objective": ArgumentQuery, "numResults": ArgumentMaxResults},
	}
}
