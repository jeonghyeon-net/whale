package web_fetch

import (
	"html"
	"strconv"
	"strings"
)

type tag struct {
	name         string
	isEnd        bool
	isSelfClosed bool
	isHidden     bool
	isShownLater bool
	start        int
	address      string
	source       string
	alternative  string
	rawText      string
}

func (s *scanner) takeTag() tag {
	s.fill()
	if !startsMarkup(s.rest) {
		return {}
	}
	if strings.HasPrefix(s.rest, "<!--") {
		s.take(2)
		s.takeUntil("-->")
		return {}
	}
	s.take(1)
	found := tag{isEnd: strings.HasPrefix(s.rest, "/")}
	if found.isEnd {
		s.take(1)
	}
	if s.rest == "" || !isLetter(s.rest[0]) {
		s.takeUntil(">")
		return {}
	}
	found.name = strings.ToLower(s.takeBefore(isNameEnd))
	for s.readAttribute(&found) {
	}
	if !found.isEnd && !found.isSelfClosed && isRawText(found.name) {
		found.rawText = s.takeRawText(found.name)
	}
	return found
}

func isRawText(name string) bool {
	switch name {
	case "script", "style", "noscript", "iframe", "textarea", "title":
		return true
	}
	return false
}

func isNameEnd(letter rune) bool {
	return isSpace(letter) || letter == '/' || letter == '>' || letter == '='
}

func isValueEnd(letter rune) bool {
	return isSpace(letter) || letter == '>'
}

func (s *scanner) readAttribute(tag *tag) (hasMore bool) {
	s.skipSpace()
	switch {
	case s.rest == "":
		return false
	case s.rest[0] == '>':
		s.take(1)
		return false
	case s.rest[0] == '/':
		s.take(1)
		tag.isSelfClosed = strings.HasPrefix(s.rest, ">")
	default:
		name := s.takeBefore(isNameEnd)
		tag.set(name, s.takeValue())
	}
	return true
}

func (s *scanner) takeValue() string {
	s.skipSpace()
	if !strings.HasPrefix(s.rest, "=") {
		return ""
	}
	s.take(1)
	s.skipSpace()
	if s.rest != "" && (s.rest[0] == '"' || s.rest[0] == '\'') {
		return s.takeUntil(s.take(1))
	}
	return s.takeBefore(isValueEnd)
}

func (t *tag) set(name, value string) {
	switch strings.ToLower(name) {
	case "href":
		t.address = html.UnescapeString(value)
	case "src":
		t.source = html.UnescapeString(value)
	case "alt":
		t.alternative = html.UnescapeString(value)
	case "hidden":
		t.isHidden = true
		t.isShownLater = t.isShownLater || strings.EqualFold(value, "until-found")
	case "id":
		t.isShownLater = t.isShownLater || strings.HasPrefix(value, "S:")
	case "role":
		t.isShownLater = t.isShownLater || strings.EqualFold(value, "tabpanel")
	case "start":
		t.start, _ = strconv.Atoi(value)
	case "aria-hidden":
		t.isHidden = t.isHidden || value == "true"
	case "style":
		style := strings.ReplaceAll(strings.ToLower(value), " ", "")
		t.isHidden = t.isHidden || strings.Contains(style, "display:none") || strings.Contains(style, "visibility:hidden")
	}
}
