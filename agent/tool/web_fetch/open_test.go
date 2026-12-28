package web_fetch

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnescapedQueriesAreSent(t *testing.T) {
	pages := http.NewServeMux()
	pages.HandleFunc("/moved", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Location", "/?q=두 번째&x=%20")
		writer.WriteHeader(http.StatusFound)
	})
	pages.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Encoding", "identity")
		writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
		writer.Write([]byte("got " + request.URL.Query().Get("q")))
	})
	server := httptest.NewServer(pages)
	defer server.Close()
	wantContains(t, mustRun(t, server.URL+"/?q=한글 검색&x=%20"), "got 한글 검색")
	wantContains(t, mustRun(t, server.URL+"/moved"), "got 두 번째")
}
