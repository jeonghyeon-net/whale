package openai_chat_completions

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func stayConnected(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	w.(http.Flusher).Flush()
	<-r.Context().Done()
}

func neverAnswer(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

func TestStreamGivesUpOnSilentServer(t *testing.T) {
	for _, handler := range []http.HandlerFunc{stayConnected, neverAnswer} {
		requireSilenceError(t, handler)
	}
}

func requireSilenceError(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	defer server.Close()
	endpoint := Endpoint{URL: server.URL, MaxSilence: 50 * time.Millisecond}
	var last *Error
	for _, err := range endpoint.Stream(t.Context(), {Model: "m"}) {
		last = err
	}
	if last == nil || last.Kind != ErrorKindConnection || last.Message != "no data received for 50ms" {
		t.Fatal(last)
	}
}
