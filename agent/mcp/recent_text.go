package mcp

import (
	"bytes"
	"sync"
)

type recentText struct {
	maxBytes int
	mutex    sync.Mutex
	text     []byte
}

func (r *recentText) Write(data []byte) (int, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.text = append(r.text, data[max(0, len(data)-r.maxBytes):]...)
	if len(r.text) > 2*r.maxBytes {
		r.text = bytes.Clone(r.text[len(r.text)-r.maxBytes:])
	}
	return len(data), nil
}

func (r *recentText) quote() string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	end := r.text[max(0, len(r.text)-r.maxBytes):]
	end = bytes.TrimSpace(bytes.ToValidUTF8(end, nil))
	if len(end) == 0 {
		return ""
	}
	return "; the end of its error output:\n" + string(end)
}
