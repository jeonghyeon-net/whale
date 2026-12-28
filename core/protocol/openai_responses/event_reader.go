package openai_responses

import (
	"bufio"
	"bytes"
	"cmp"
	"io"
)

const maxLineBytes = 64 << 20

type eventReader struct {
	lines    *bufio.Scanner
	name     []byte
	finished bool
}

func newEventReader(body io.Reader) *eventReader {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLineBytes)
	return &eventReader{lines: lines}
}

func (r *eventReader) sendNext(yield func(Event, error) bool) bool {
	event, err := r.next()
	return err != io.EOF && yield(event, err) && err == nil
}

func (r *eventReader) next() (event Event, err error) {
	for event == nil && err == nil && r.lines.Scan() {
		event, err = r.readLine(r.lines.Bytes())
	}
	if event == nil && err == nil {
		err = r.end()
	}
	return event, err
}

func (r *eventReader) readLine(line []byte) (Event, error) {
	field, value, _ := bytes.Cut(line, []byte(":"))
	value = bytes.TrimSpace(value)
	switch string(field) {
	case "event":
		r.name = append(r.name[:0], value...)
	case "data":
		return r.decode(value)
	}
	return nil, nil
}

func (r *eventReader) end() error {
	if r.finished {
		return cmp.Or(r.lines.Err(), io.EOF)
	}
	return cmp.Or(r.lines.Err(), io.ErrUnexpectedEOF)
}
