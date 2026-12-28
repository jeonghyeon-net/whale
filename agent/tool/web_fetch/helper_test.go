package web_fetch

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func serve(t *testing.T, contentType, body string) string {
	t.Helper()
	return serveWith(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header()["Content-Type"] = []string{contentType}
		writer.Write([]byte(body))
	})
}

func serveWith(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func useCache(t *testing.T, directory string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", directory)
	t.Setenv("HOME", directory)
}

func run(t *testing.T, address string) (string, error) {
	t.Helper()
	data, err := json.Marshal(arguments{URL: address})
	if err != nil {
		t.Fatal(err)
	}
	return Tool{MaxOutputBytes: 1000}.Run(t.Context(), data)
}

func mustRun(t *testing.T, address string) string {
	t.Helper()
	text, err := run(t, address)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func mustFail(t *testing.T, address string) string {
	t.Helper()
	text, err := run(t, address)
	if err == nil {
		t.Fatalf("got %q, want an error", text)
	}
	return err.Error()
}

func wantText(t *testing.T, text, want string) {
	t.Helper()
	if text != want {
		t.Fatalf("got %q, want %q", text, want)
	}
}

func wantContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("got %.600q, want it to contain %q", text, want)
	}
}

func markdown(t testing.TB, source string) string {
	t.Helper()
	base, err := url.Parse("https://site.test/docs/page")
	if err != nil {
		t.Fatal(err)
	}
	var target strings.Builder
	writeMarkdown(&target, strings.NewReader(source), base)
	return target.String()
}
