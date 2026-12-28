package mcp

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"io"
)

var errNoAnswer = errors.New("the connection closed before the answer arrived; the call may have run")

type eventReader struct {
	lines *bufio.Scanner
	data  []byte
}

func newEventReader(body io.Reader) *eventReader {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxMessageBytes())
	return &eventReader{lines: lines}
}

func (r *eventReader) next() bool {
	r.data = nil
	for len(r.data) <= maxMessageBytes() && r.lines.Scan() && r.takeLine(r.lines.Bytes()) {
	}
	return len(r.data) > 0 && len(r.data) <= maxMessageBytes()
}

func (r *eventReader) takeLine(line []byte) (wantsMore bool) {
	if value, isData := bytes.CutPrefix(line, []byte("data:")); isData {
		r.data = append(append(r.data, value...), '\n')
	}
	return len(line) > 0 || len(r.data) == 0
}

func (r *eventReader) failure() error {
	if len(r.data) > 0 || errors.Is(r.lines.Err(), bufio.ErrTooLong) {
		return errTooLarge
	}
	return cmp.Or(r.lines.Err(), errNoAnswer)
}
