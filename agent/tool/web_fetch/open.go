package web_fetch

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

const bufferBytes = 64 << 10

const mostRedirects = 10

var client = &http.Client{CheckRedirect: func(next *http.Request, earlier []*http.Request) error {
	next.URL.RawQuery = escapeQuery(next.URL.RawQuery)
	if len(earlier) >= mostRedirects {
		return fmt.Errorf("stopped after %d redirects", mostRedirects)
	}
	return nil
}}

var unsafeInQuery = regexp.MustCompile("[^!-~]|[\"<>`]")

func escapeQuery(query string) string {
	return unsafeInQuery.ReplaceAllStringFunc(query, url.PathEscape)
}

func (p *patience) open(address string) (*page, error) {
	request, err := http.NewRequestWithContext(p.context, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.URL.RawQuery = escapeQuery(request.URL.RawQuery)
	request.Header = http.Header{
		"User-Agent": {"whale"},
		"Accept":     {"text/markdown,text/html,application/xhtml+xml,text/*;q=0.9,application/json;q=0.8,*/*;q=0.5"},
	}
	response, err := client.Do(request)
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
	return {response: response, body: body, content: content, beginning: beginning, converted: response.Body}, nil
}
