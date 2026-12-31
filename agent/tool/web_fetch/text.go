package web_fetch

import "bytes"

func (s *scanner) takeText() string {
	s.fill()
	start := bytes.IndexByte(s.rest, '<')
	for start >= 0 && !startsMarkup(s.rest[start:]) {
		start = indexAfter(s.rest, "<", start+1)
	}
	if start < 0 {
		start = s.wholeWords()
	}
	return s.take(start)
}

func (s *scanner) wholeWords() int {
	if end := bytes.LastIndexAny(s.rest, "&< \n"); end > 0 && !s.isDone {
		return end
	}
	return len(s.rest)
}

func startsMarkup(rest []byte) bool {
	return len(rest) > 1 && rest[0] == '<' && (isLetter(rest[1]) || rest[1] == '/' || rest[1] == '!' || rest[1] == '?')
}

func isLetter(letter byte) bool {
	return 'a' <= letter|0x20 && letter|0x20 <= 'z'
}

func (s *scanner) takeRawText(name string) string {
	s.fill()
	end := indexEndTag(s.rest, name)
	for end < 0 && s.hasMore() {
		s.dropAllBut(len("</") + len(name) - 1)
		s.fill()
		end = indexEndTag(s.rest, name)
	}
	return s.take(max(end, 0))
}

func indexEndTag(text []byte, name string) int {
	end := bytes.Index(text, []byte("</"))
	for end >= 0 && !hasName(text[end+len("</"):], name) {
		end = indexAfter(text, "</", end+len("</"))
	}
	return end
}

func hasName(text []byte, name string) bool {
	return len(text) >= len(name) && bytes.EqualFold(text[:len(name)], []byte(name))
}
