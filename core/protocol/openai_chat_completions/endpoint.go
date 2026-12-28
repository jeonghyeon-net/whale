package openai_chat_completions

import (
	"cmp"
	"context"
	"iter"
	"maps"
	"net/http"
)

type Endpoint struct {
	URL        string
	Header     http.Header
	HTTPClient *http.Client
}

var _ Client = Endpoint{}

func (e Endpoint) Stream(ctx context.Context, request Request) iter.Seq2[Chunk, error] {
	return func(yield func(Chunk, error) bool) {
		e.sendAndRead(ctx, request, yield)
	}
}

func (e Endpoint) sendAndRead(ctx context.Context, request Request, yield func(Chunk, error) bool) {
	response, err := e.send(ctx, request)
	if err != nil {
		yield({}, err)
		return
	}
	defer response.Body.Close()
	chunks := newChunkReader(response.Body)
	wantsMore := true
	for wantsMore && chunks.next() {
		wantsMore = yield(chunks.received.Chunk, nil)
	}
	if wantsMore && chunks.err != nil {
		yield({}, chunks.err)
	}
}

func (e Endpoint) send(ctx context.Context, request Request) (*http.Response, error) {
	httpRequest, err := e.newHTTPRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	response, err := cmp.Or(e.HTTPClient, defaultHTTPClient).Do(httpRequest)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, readError(response)
	}
	return response, nil
}

func (e Endpoint) newHTTPRequest(ctx context.Context, request Request) (*http.Request, error) {
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, e.URL, nil)
	if err != nil {
		return nil, err
	}
	maps.Copy(httpRequest.Header, e.Header)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept-Encoding", "identity")
	return httpRequest, setBody(httpRequest, request)
}
