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
	payload  chunkPayload
	finished bool
}

type chunkPayload struct {
	Chunk
	Error Error `json:"error"`
}

func newChunkReader(body io.Reader) *chunkReader {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLineBytes)
	return &chunkReader{lines: lines}
}

func (r *chunkReader) sendNext(yield func(Chunk, error) bool) bool {
	chunk, err := r.next()
	return err != io.EOF && yield(chunk, err) && err == nil
}

func (r *chunkReader) next() (Chunk, error) {
	var data []byte
	for data == nil && r.lines.Scan() {
		data = chunkData(r.lines.Bytes())
	}
	if data == nil {
		return {}, r.end()
	}
	return r.decode(data)
}

func chunkData(line []byte) []byte {
	data, isData := bytes.CutPrefix(line, []byte("data:"))
	data = bytes.TrimSpace(data)
	if !isData || string(data) == "[DONE]" {
		return nil
	}
	return data
}

func (r *chunkReader) decode(data []byte) (Chunk, error) {
	r.payload = {}
	if err := json.Unmarshal(data, &r.payload); err != nil {
		return {}, err
	}
	if r.payload.Error.Message != "" {
		return {}, &r.payload.Error
	}
	for _, choice := range r.payload.Choices {
		r.finished = r.finished || choice.FinishReason != ""
	}
	return r.payload.Chunk, nil
}

func (r *chunkReader) end() error {
	if r.finished {
		return cmp.Or(r.lines.Err(), io.EOF)
	}
	return cmp.Or(r.lines.Err(), io.ErrUnexpectedEOF)
}
