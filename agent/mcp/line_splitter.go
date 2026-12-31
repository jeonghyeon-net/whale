package mcp

import "bytes"

type lineSplitter struct {
	partial []byte
	handle  func([]byte)
	fail    func(error)
	limit   int
}

func (s *lineSplitter) maxBytes() int {
	if s.limit > 0 {
		return s.limit
	}
	return maxMessageBytes()
}

func (s *lineSplitter) Write(data []byte) (int, error) {
	total := len(data)
	line, rest, found := bytes.Cut(data, []byte("\n"))
	for found {
		complete := line
		if len(s.partial) > 0 {
			complete = append(s.partial, line...)
		}
		if len(complete) > s.maxBytes() {
			s.fail(errTooLarge)
			return 0, errTooLarge
		}
		s.handle(complete)
		s.partial = nil
		line, rest, found = bytes.Cut(rest, []byte("\n"))
	}
	s.partial = append(s.partial, line...)
	if len(s.partial) > s.maxBytes() {
		s.fail(errTooLarge)
		return 0, errTooLarge
	}
	return total, nil
}
