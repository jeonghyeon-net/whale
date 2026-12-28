package web_search

import "slices"

func merge(outcomes []outcome) []source {
	longest := 0
	for _, outcome := range outcomes {
		longest = max(longest, len(outcome.answer.sources))
	}
	var merged []source
	for rank := range longest {
		merged = append(merged, sourcesAt(rank, outcomes)...)
	}
	seen := map[string]bool{}
	return slices.DeleteFunc(merged, func(source source) bool {
		isRepeated := seen[source.URL]
		seen[source.URL] = true
		return isRepeated
	})
}

func sourcesAt(rank int, outcomes []outcome) []source {
	var found []source
	for _, outcome := range outcomes {
		sources := outcome.answer.sources
		found = append(found, sources[min(rank, len(sources)):min(rank+1, len(sources))]...)
	}
	return found
}
