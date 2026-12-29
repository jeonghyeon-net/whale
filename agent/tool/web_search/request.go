package web_search

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"
)

const defaultMaxSilence = 30 * time.Second

func (s *Service) search(ctx context.Context, query query, count int) (answer, error) {
	if s.find == nil {
		return s.searchMCP(ctx, query, count)
	}
	found, err := s.find(ctx, s, query, count)
	found.sources = slices.DeleteFunc(found.sources, source.isUnusable)
	if err == nil && len(found.sources) == 0 {
		err = errNoSources
	}
	return found, err
}

func (s *Service) searchMCP(parent context.Context, query query, count int) (answer, error) {
	body, err := s.encodeCall(query, count)
	if err != nil {
		return {}, err
	}
	silence := cmp.Or(time.Duration(s.MaxSilenceSeconds)*time.Second, defaultMaxSilence)
	ctx, giveUp := context.WithCancelCause(parent)
	defer giveUp(nil)
	timer := time.AfterFunc(silence, func() { giveUp(fmt.Errorf("sent nothing for %s", silence)) })
	defer timer.Stop()
	found, err := s.ask(ctx, body, func() { timer.Reset(silence) })
	if ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	return found, err
}

func (s *Service) ask(ctx context.Context, body []byte, onProgress func()) (answer, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL, bytes.NewReader(body))
	if err != nil {
		return {}, err
	}
	request.Header = s.header()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return {}, err
	}
	defer response.Body.Close()
	result, err := readResult(response, watchedReader{response.Body, onProgress})
	if response.StatusCode != http.StatusOK {
		return {}, refusal{reason: response.Status + reasonAfter(err), wait: retryAfter(response.Header)}
	}
	if err != nil {
		return {}, err
	}
	return result.answer(), nil
}

type watchedReader struct {
	source     io.Reader
	onProgress func()
}

func (r watchedReader) Read(space []byte) (int, error) {
	r.onProgress()
	return r.source.Read(space)
}
