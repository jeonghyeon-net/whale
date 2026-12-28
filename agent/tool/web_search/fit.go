package web_search

import "strings"

func fit(parts []string, maxBytes int) (text string, isCut bool) {
	if len(parts) == 0 {
		return "No results found.", false
	}
	fitted := make([]string, len(parts))
	for i, part := range parts {
		fitted[i] = shorten(part, maxBytes/(len(parts)-i))
		isCut = isCut || fitted[i] != part
		maxBytes = max(maxBytes-len(fitted[i]), 0)
	}
	return strings.Join(fitted, "\n"), isCut
}

func shorten(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	return strings.ToValidUTF8(text[:maxBytes], "") + "…"
}
