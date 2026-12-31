package openai_chat_completions

import (
	"cmp"
	"context"
	"errors"
	"iter"
	"maps"
	"net/http"
	"time"
)

const postFinishGrace = time.Second

var errPostFinish = errors.New("post-finish grace elapsed")

type Endpoint struct {
	URL        string
	Header     http.Header
	HTTPClient *http.Client
	MaxSilence time.Duration
}

var _ Client = Endpoint{}

func (e Endpoint) Stream(ctx context.Context, request Request) iter.Seq2[Chunk, *Error] {
	return func(yield func(Chunk, *Error) bool) {
		e.sendAndRead(ctx, request, yield)
	}
}

func (e Endpoint) sendAndRead(ctx context.Context, request Request, yield func(Chunk, *Error) bool) {
	limited, silence := e.limitSilence(ctx)
	defer silence.end()
	response, err := e.send(limited, request)
	if err != nil {
		yield({}, err.orCanceled(limited))
		return
	}
	defer response.Body.Close()
	chunks := newChunkReader(silence.watch(response.Body))
	wantsMore := true
	var postFinish *time.Timer
	defer func() {
		if postFinish != nil {
			postFinish.Stop()
		}
	}()
	for wantsMore && chunks.next() {
		if chunks.finished && postFinish == nil {
			postFinish = time.AfterFunc(postFinishGrace, func() { silence.cancel(errPostFinish) })
		}
		wantsMore = yield(chunks.received.Chunk, nil)
	}
	if wantsMore && chunks.err != nil {
		if !(chunks.finished && ctx.Err() == nil && limited.Err() != nil) {
			yield({}, chunks.err.orCanceled(limited))
			return
		}
	}
	if wantsMore && chunks.err == nil && (chunks.finished || chunks.done) && limited.Err() == nil {
		drainBody(response.Body)
	}
}

func (e Endpoint) send(ctx context.Context, request Request) (*http.Response, *Error) {
	httpRequest, err := e.newHTTPRequest(ctx, request)
	if err != nil {
		return nil, newError(ErrorKindInvalidRequest, err)
	}
	response, err := cmp.Or(e.HTTPClient, defaultHTTPClient).Do(httpRequest)
	if err != nil {
		return nil, newError(ErrorKindConnection, err)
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
