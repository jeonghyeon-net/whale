package openai_chat_completions

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json/v2"
	"io"
)

const maxLineBytes = 64 << 20

type chunkReader struct {
	lines    *bufio.Scanner
	received chunkOrError
	finished bool
	err      error
}

type chunkOrError struct {
	Chunk
	Error *Error `json:"error"`
}

func newChunkReader(body io.Reader) *chunkReader {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLineBytes)
	return &chunkReader{lines: lines}
}

func (r *chunkReader) next() bool {
	data := r.nextData()
	if data == nil {
		r.err = r.endError()
		return false
	}
	r.received = {}
	r.err = json.Unmarshal(data, &r.received)
	if r.err == nil && r.received.Error != nil {
		r.err = r.received.Error
	}
	r.finished = r.finished || r.received.hasFinishReason()
	return r.err == nil
}

func (r *chunkReader) nextData() []byte {
	var data []byte
	for data == nil && r.lines.Scan() {
		data = dataInLine(r.lines.Bytes())
	}
	return data
}

func dataInLine(line []byte) []byte {
	data, isData := bytes.CutPrefix(line, []byte("data:"))
	data = bytes.TrimSpace(data)
	if !isData || string(data) == "[DONE]" {
		return nil
	}
	return data
}

func (r *chunkReader) endError() error {
	if r.finished {
		return r.lines.Err()
	}
	return cmp.Or(r.lines.Err(), io.ErrUnexpectedEOF)
}
