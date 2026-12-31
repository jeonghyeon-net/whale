package web_fetch

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestFetchReturnsMarkdownOfThePage(t *testing.T) {
	address := serve(t, "text/html", "<title>T</title><p>Hello <a href=/x>x</a>")
	want := "Fetched " + address + " (HTTP 200)\n\n" + externalNotice + "\n\nTitle: T\n\nHello [x](" + address + "/x)"
	if got := mustRun(t, address); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchReturnsTextAsItIs(t *testing.T) {
	for contentType, body := range map[string]string{
		"application/json": `{"a": "<b>&amp;"}`,
		"text/markdown":    "# a\n\n  b\n",
		"text/plain":       "<html><p>x",
	} {
		wantContains(t, mustRun(t, serve(t, contentType, body))+"END", "\n\n"+body+"END")
	}
	wantContains(t, mustRun(t, serve(t, "", "<html><p>x")), "\n\nx")
}

func TestFetchDecodesCharsets(t *testing.T) {
	for _, page := range [][3]string{
		{"text/plain; charset=ISO-8859-1", "caf\xe9 \x80", "café €"},
		{"text/plain", "\xeb\xac\xb8서", "문서"},
		{"text/html", "<meta charset=windows-1252>\x93a\x94", "“a”"},
		{"text/plain; charset=euc-kr", "really UTF-8 문서", "really UTF-8 문서"},
		{"text/html", "<meta charset='EUC-KR'><p>\xb9\xae\xbc\xad", "문서"},
		{"text/html; charset=euc-kr", "<p>" + strings.Repeat("\xb9\xae\xbc\xad", 50_000), "문서문서"},
		{"text/html; charset=EUC-KR", "<p>\x8c\x63\xb9\xe6\xb0\xa2\xc7\xcf", "똠방각하"},
		{"text/plain; charset=Shift_JIS", "\x93\xfa\x96\x7b", "日本"},
		{"text/plain", "\xff\xfea\x00", "\n\na"},
		{"text/plain; charset=nonsense", "\xb9\xae", `encoded as "nonsense", which web_fetch cannot decode`},
		{"text/plain; charset=--help", "\xb9\xae", `encoded as "--help"`},
	} {
		wantContains(t, mustRun(t, serve(t, page[0], page[1])), page[2])
	}
}

func TestFetchExplainsWhatIsNotText(t *testing.T) {
	wantContains(t, mustRun(t, serve(t, "text/html", "%PDF-1.7 x")), "[Not text: application/pdf, 10 bytes.")
	wantContains(t, mustRun(t, serve(t, "text/plain", "")), "[The answer is empty.]")
	wantContains(t, mustRun(t, serve(t, "text/html", "<title>App</title><div id=root>")), "Title: App\n\n[The page has no")
	address := serveWith(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Encoding", "br")
		writer.Write([]byte("text"))
	})
	wantContains(t, mustRun(t, address), `compressed with "br"`)
}

func TestFetchShowsStatusAndFinalAddress(t *testing.T) {
	routes := http.NewServeMux()
	routes.Handle("/loop", http.RedirectHandler("/loop", http.StatusFound))
	routes.Handle("/old", http.RedirectHandler("/new", http.StatusFound))
	routes.HandleFunc("/new", func(writer http.ResponseWriter, request *http.Request) {
		http.Error(writer, "agent "+request.UserAgent(), http.StatusNotFound)
	})
	address := serveWith(t, routes.ServeHTTP)
	wantContains(t, mustRun(t, address+"/old"), "Fetched "+address+"/new (HTTP 404)")
	wantContains(t, mustRun(t, address+"/old"), "agent whale")
	wantContains(t, mustFail(t, address+"/loop"), "stopped after 10 redirects")
}

func TestFetchSavesLongText(t *testing.T) {
	useCache(t, t.TempDir())
	body := strings.Repeat("a line of text 가\n", 100_000)
	got := mustRun(t, serve(t, "text/plain", body))
	if len(got) > 1300 {
		t.Fatalf("returned %d bytes", len(got))
	}
	wantContains(t, got, "가\n\n(Content truncated after line ")
	_, path, _ := strings.Cut(strings.TrimSuffix(got, ")"), "Saved text: ")
	saved, err := os.ReadFile(path)
	if err != nil || !strings.HasSuffix(string(saved), "\n\n"+body) {
		t.Fatalf("saved %d bytes, error %v", len(saved), err)
	}
}

func TestFetchTellsWhenSavingFails(t *testing.T) {
	useCache(t, "/dev/null")
	got := mustRun(t, serve(t, "text/plain", strings.Repeat("text\n", 100_000)))
	wantContains(t, got, " Saving the rest failed: mkdir /dev/null")
}

func TestFetchStreamsCompressedPages(t *testing.T) {
	useCache(t, t.TempDir())
	page := compress(strings.Repeat("<div><ul><blockquote><table><tr><td></table>", 1000), 500)
	address := serveWith(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Encoding", "gzip")
		writer.Header().Set("Content-Type", "text/html")
		writer.Write(page)
	})
	before := reservedMemory()
	wantContains(t, mustRun(t, address), "the end")
	if used := reservedMemory() - before; used > 16<<20 {
		t.Fatalf("used %d bytes of memory", used)
	}
}

func compress(block string, times int) []byte {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	for range times {
		io.WriteString(writer, block)
	}
	io.WriteString(writer, "the end")
	writer.Close()
	return compressed.Bytes()
}

func TestFetchShowsWhatArrivedBeforeTheAnswerBroke(t *testing.T) {
	address := serveWith(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "100")
		fmt.Fprint(writer, "partial")
	})
	wantContains(t, mustRun(t, address), "partial\n\n(The answer is incomplete: unexpected EOF.)")
}

func TestFetchStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	address := serveWith(t, func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "partial")
		writer.(http.Flusher).Flush()
		cancel()
		<-request.Context().Done()
	})
	_, err := Tool{MaxOutputBytes: 1000}.Run(ctx, []byte(`{"url": "`+address+`"}`))
	if err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}

func TestFetchRefusesWhatIsNotAWebAddress(t *testing.T) {
	for _, address := range []string{"", "go.dev", "file:///etc/passwd", "http://"} {
		wantContains(t, mustFail(t, address), "must start with http:// or https://")
	}
	wantContains(t, mustFail(t, "http://127.0.0.1:1"), "connection refused")
}

func TestOldOutputFilesAreRemovedUnlessInUse(t *testing.T) {
	useCache(t, t.TempDir())
	inUse, unused, newest := saveFile(t), saveFile(t), saveFile(t)
	unused.Close()
	newest.Close()
	defer inUse.Close()
	removeOldestFiles(filepath.Dir(inUse.Name()), 5)
	files, err := filepath.Glob(filepath.Dir(inUse.Name()) + "/*")
	if want := []string{inUse.Name(), newest.Name()}; err != nil || !slices.Equal(files, want) {
		t.Fatalf("got %q, want %q", files, want)
	}
}

func TestOldOutputFilesAreKeptWhenLockingFails(t *testing.T) {
	original := flock
	defer func() { flock = original }()
	for _, lockErr := range []error{syscall.EWOULDBLOCK, syscall.EINVAL, syscall.EINTR} {
		directory := t.TempDir()
		path := filepath.Join(directory, "old.md")
		if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
		flock = func(int, int) error { return lockErr }
		removeOldestFiles(directory, 0)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("file removed when locking returned %v: %v", lockErr, err)
		}
	}
}

func TestCreateOutputFileRemovesTemporaryFileWhenLockingFails(t *testing.T) {
	useCache(t, t.TempDir())
	original := flock
	defer func() { flock = original }()
	flock = func(int, int) error { return syscall.ENOLCK }
	file, _, err := createOutputFile()
	if err == nil {
		file.Close()
		t.Fatal("createOutputFile succeeded with a failed flock")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(cache, "whale", "web_fetch_output"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary files remained after failed locking: %v", entries)
	}
}

func saveFile(t *testing.T) *os.File {
	t.Helper()
	file, _, err := createOutputFile()
	if err != nil {
		t.Fatal(err)
	}
	file.WriteString("12345")
	return file
}

func reservedMemory() int64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return int64(memory.HeapSys)
}
