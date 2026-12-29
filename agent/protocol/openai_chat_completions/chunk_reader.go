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
	err      *Error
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
	r.err = r.received.decode(data)
	r.finished = r.finished || r.received.hasFinishReason()
	return r.err == nil
}

func (c *chunkOrError) decode(data []byte) *Error {
	if err := json.Unmarshal(data, c, acceptSloppyJSON); err != nil {
		return errorInBrokenData(data, err)
	}
	if c.Error == nil {
		c.Error = c.interruption()
	}
	if c.Error != nil {
		c.Error.Kind = c.Error.classify()
	}
	return c.Error
}

func (r *chunkReader) nextData() []byte {
	var data []byte
	for data == nil && r.lines.Scan() {
		data = dataInLine(r.lines.Bytes())
	}
	if string(data) == "[DONE]" {
		return nil
	}
	return data
}

func dataInLine(line []byte) []byte {
	data, isData := bytes.CutPrefix(line, []byte("data:"))
	data = bytes.TrimSpace(data)
	if !isData || len(data) == 0 {
		return nil
	}
	return data
}

func (r *chunkReader) endError() *Error {
	if r.finished {
		return nil
	}
	return newError(ErrorKindConnection, cmp.Or(r.lines.Err(), io.ErrUnexpectedEOF))
}
