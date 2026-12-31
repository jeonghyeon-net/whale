package opencode

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchBoundsAnswersAndRefusals(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/large" {
			io.WriteString(w, strings.Repeat("x", maxAnswerBytes+1))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, strings.Repeat("x", maxRefusalBytes+1))
	}))
	defer server.Close()
	for _, path := range []string{"/large", "/refuse"} {
		_, err := fetch[usageAnswer](t.Context(), source{
			url: server.URL + path, header: http.Header{}, maxSilence: time.Second,
		})
		if err == nil || !strings.Contains(err.Error(), "the answer is too large") {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func TestSilentFetchKeepsItsCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	_, err := fetch[usageAnswer](t.Context(), source{
		url: server.URL, header: http.Header{}, maxSilence: 20 * time.Millisecond,
	})
	if err == nil || !strings.Contains(err.Error(), "no data received for 20ms") {
		t.Fatal(err)
	}
}

func TestStalledRefusalKeepsItsCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	start := time.Now()
	_, err := fetch[usageAnswer](t.Context(), source{
		url: server.URL, header: http.Header{}, maxSilence: 20 * time.Millisecond,
	})
	if err == nil || !strings.Contains(err.Error(), "no data received for 20ms") {
		t.Fatal(err)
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
	go func() {
		<-started
		cancel()
	}()
	_, err := fetch[usageAnswer](ctx, source{
		url: server.URL, header: http.Header{}, maxSilence: time.Minute,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}
