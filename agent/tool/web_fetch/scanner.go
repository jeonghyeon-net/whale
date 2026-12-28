package web_fetch

import (
	"io"
	"strings"
)

type scanner struct {
	source io.Reader
	buffer [bufferBytes]byte
	rest   string
	isDone bool
}

func (s *scanner) fill() {
	for len(s.rest) < bufferBytes/2 && !s.isDone {
		length, err := s.source.Read(s.buffer[:])
		s.rest += string(s.buffer[:length])
		s.isDone = err != nil
	}
}

func (s *scanner) hasMore() bool {
	s.fill()
	return s.rest != ""
}

func (s *scanner) take(length int) string {
	taken := s.rest[:length]
	s.rest = s.rest[length:]
	return taken
}

func (s *scanner) skipSpace() {
	for s.hasMore() && isSpace(rune(s.rest[0])) {
		s.rest = strings.TrimLeftFunc(s.rest, isSpace)
	}
}

func isSpace(letter rune) bool {
	switch letter {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	}
	return false
}

func (s *scanner) takeBefore(isEnd func(rune) bool) string {
	if end := strings.IndexFunc(s.rest, isEnd); end >= 0 {
		return s.take(end)
	}
	return s.take(len(s.rest))
}

func (s *scanner) takeUntil(end string) string {
	s.fill()
	if taken, after, found := strings.Cut(s.rest, end); found {
		s.rest = after
		return taken
	}
	for s.hasMore() && !strings.Contains(s.rest, end) {
		s.dropAllBut(len(end) - 1)
	}
	_, s.rest, _ = strings.Cut(s.rest, end)
	return ""
}

func (s *scanner) dropAllBut(length int) {
	if s.isDone {
		length = 0
	}
	s.take(max(len(s.rest)-length, 0))
}

func indexAfter(text, part string, start int) int {
	if next := strings.Index(text[start:], part); next >= 0 {
		return start + next
	}
	return -1
}
