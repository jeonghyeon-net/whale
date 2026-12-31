package web_fetch

import (
	"bytes"
	"io"
)

type scanner struct {
	source io.Reader
	buffer [bufferBytes]byte
	rest   []byte
	isDone bool
}

func (s *scanner) fill() {
	for len(s.rest) < bufferBytes/2 && !s.isDone {
		length, err := s.source.Read(s.buffer[:])
		s.rest = append(s.rest, s.buffer[:length]...)
		s.isDone = err != nil
	}
}

func (s *scanner) hasMore() bool {
	s.fill()
	return len(s.rest) > 0
}

func (s *scanner) take(length int) string {
	if length <= 0 {
		return ""
	}
	taken := string(s.rest[:length])
	s.advance(length)
	return taken
}

func (s *scanner) advance(length int) {
	s.rest = s.rest[length:]
	if len(s.rest) == 0 {
		s.rest = nil
	}
}

func (s *scanner) skipSpace() {
	for s.hasMore() && len(s.rest) > 0 && isSpace(rune(s.rest[0])) {
		s.rest = bytes.TrimLeftFunc(s.rest, isSpace)
	}
	if len(s.rest) == 0 {
		s.rest = nil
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
	if end := bytes.IndexFunc(s.rest, isEnd); end >= 0 {
		return s.take(end)
	}
	return s.take(len(s.rest))
}

func (s *scanner) takeUntil(end string) string {
	s.fill()
	needle := []byte(end)
	if taken, after, found := bytes.Cut(s.rest, needle); found {
		result := string(taken)
		s.rest = after
		if len(s.rest) == 0 {
			s.rest = nil
		}
		return result
	}
	for s.hasMore() && !bytes.Contains(s.rest, needle) {
		s.dropAllBut(len(end) - 1)
	}
	_, s.rest, _ = bytes.Cut(s.rest, needle)
	if len(s.rest) == 0 {
		s.rest = nil
	}
	return ""
}

func (s *scanner) dropAllBut(length int) {
	if s.isDone {
		length = 0
	}
	s.advance(max(len(s.rest)-length, 0))
}

func indexAfter(text []byte, part string, start int) int {
	if next := bytes.Index(text[start:], []byte(part)); next >= 0 {
		return start + next
	}
	return -1
}
