package openai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	responses "github.com/jeonghyeon-net/whale/agent/protocol/openai_responses"
)

func TestFetchBoundsAnswersAndRefusals(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/large" {
			io.WriteString(w, strings.Repeat("x", maxAnswerBytes+1))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, strings.Repeat("x", maxProblemBytes+1))
	}))
	defer server.Close()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/large", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := fetch[modelList](request, time.Second); failure == nil || !strings.Contains(failure.Message, "the answer is too large") {
		t.Fatalf("%+v", failure)
	}
	request, err = http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/refuse", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := fetch[modelList](request, time.Second); failure == nil ||
		failure.StatusCode != http.StatusBadRequest || len(failure.Message) > maxProblemBytes+100 {
		t.Fatalf("%+v", failure)
	}
}

func TestStalledRefusalKeepsItsCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, failure := fetch[modelList](request, 20*time.Millisecond)
	if failure == nil || failure.Kind != responses.ErrorKindConnection || !strings.Contains(failure.Message, "no data received for 20ms") {
		t.Fatalf("%+v", failure)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("fetch waited %s", elapsed)
	}
}

func TestCanceledRefusalKeepsItsCause(t *testing.T) {
	started := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.(http.Flusher).Flush()
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		<-started
		cancel()
	}()
	_, failure := fetch[modelList](request, time.Minute)
	if failure == nil || failure.Kind != responses.ErrorKindCanceled {
		t.Fatalf("%+v", failure)
	}
}
