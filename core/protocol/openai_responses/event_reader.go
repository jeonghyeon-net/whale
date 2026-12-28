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
	event    Event
	finished bool
	err      *Error
}

func newEventReader(body io.Reader) *eventReader {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLineBytes)
	return &eventReader{lines: lines}
}

func (r *eventReader) next() bool {
	r.event = nil
	for r.event == nil && r.err == nil && r.lines.Scan() {
		r.readLine(r.lines.Bytes())
	}
	if r.event == nil && r.err == nil {
		r.err = r.endError()
	}
	return r.event != nil
}

func (r *eventReader) readLine(line []byte) {
	field, value, _ := bytes.Cut(line, []byte(":"))
	value = bytes.TrimSpace(value)
	switch string(field) {
	case "event":
		r.name = append(r.name[:0], value...)
	case "data":
		r.readData(value)
	case "":
		r.name = r.name[:0]
	}
}

func (r *eventReader) readData(data []byte) {
	if string(data) == "[DONE]" {
		return
	}
	name := r.name
	if len(name) == 0 {
		name, r.err = typeInData(data)
	}
	if r.err == nil {
		r.event, r.err = decodeEvent(name, data)
	}
	_, isDone := r.event.(ResponseDone)
	r.finished = r.finished || isDone
}

func (r *eventReader) endError() *Error {
	if r.finished && r.lines.Err() == nil {
		return nil
	}
	return newError(ErrorKindConnection, cmp.Or(r.lines.Err(), io.ErrUnexpectedEOF))
}
