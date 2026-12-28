package mcp

import "bytes"

type lineSplitter struct {
	partial []byte
	handle  func([]byte)
	fail    func(error)
}

func (s *lineSplitter) Write(data []byte) (int, error) {
	total := len(data)
	line, rest, found := bytes.Cut(data, []byte("\n"))
	for found {
		s.handle(append(s.partial, line...))
		s.partial = nil
		line, rest, found = bytes.Cut(rest, []byte("\n"))
	}
	s.partial = append(s.partial, line...)
	if len(s.partial) > maxMessageBytes() {
		s.fail(errTooLarge)
		return 0, errTooLarge
	}
	return total, nil
}
