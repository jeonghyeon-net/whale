package web_fetch

import (
	"bufio"
	"io"
	"net/http"
)

const bufferBytes = 64 << 10

func (p *patience) open(address string) (*page, error) {
	request, err := http.NewRequestWithContext(p.context, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header = http.Header{
		"User-Agent": {"whale"},
		"Accept":     {"text/markdown,text/html,application/xhtml+xml,text/*;q=0.9,application/json;q=0.8,*/*;q=0.5"},
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, p.reason(err)
	}
	body := &patientReader{source: response.Body, patience: p}
	content := bufio.NewReaderSize(body, bufferBytes)
	beginning, err := content.Peek(bufferBytes)
	if len(beginning) == 0 && err != io.EOF {
		response.Body.Close()
		return nil, body.err
	}
	return {response: response, body: body, content: content, beginning: beginning}, nil
}
