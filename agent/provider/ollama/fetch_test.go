package ollama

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
	provider := &Provider{maxSilence: time.Second}
	for _, path := range []string{"/large", "/refuse"} {
		_, err := provider.fetch[modelList](t.Context(), account{Name: "main", URL: server.URL},
			question{method: http.MethodGet, path: path})
		if err == nil || !strings.Contains(err.Error(), "the answer is too large") {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func TestStalledRefusalKeepsItsCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	provider := &Provider{maxSilence: 20 * time.Millisecond}
	start := time.Now()
	_, err := provider.fetch[modelList](t.Context(), account{Name: "main", URL: server.URL},
		question{method: http.MethodGet, path: "/refuse"})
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
	provider := &Provider{maxSilence: time.Minute}
	_, err := provider.fetch[modelList](ctx, account{Name: "main", URL: server.URL},
		question{method: http.MethodGet, path: "/refuse"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}
