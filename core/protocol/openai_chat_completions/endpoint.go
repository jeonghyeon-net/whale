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
		e.stream(ctx, request, yield)
	}
}

func (e Endpoint) stream(ctx context.Context, request Request, yield func(Chunk, error) bool) {
	response, err := e.post(ctx, request)
	if err != nil {
		yield({}, err)
		return
	}
	defer response.Body.Close()
	chunks := newChunkReader(response.Body)
	for chunks.sendNext(yield) {
	}
}

func (e Endpoint) post(ctx context.Context, request Request) (*http.Response, error) {
	post, err := http.NewRequestWithContext(ctx, http.MethodPost, e.URL, nil)
	if err != nil {
		return nil, err
	}
	maps.Copy(post.Header, e.Header)
	post.Header.Set("Content-Type", "application/json")
	post.Header.Set("Accept-Encoding", "identity")
	if err := attachBody(post, request); err != nil {
		return nil, err
	}
	response, err := cmp.Or(e.HTTPClient, http.DefaultClient).Do(post)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, readError(response)
	}
	return response, nil
}
