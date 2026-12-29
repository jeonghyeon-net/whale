package web_fetch

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const korean = "\xb9\xae\xbc\xad"

func TestCharsetsAreFoundLate(t *testing.T) {
	for _, page := range [][3]string{
		{"text/html; charset=euc-kr", "<style>" + strings.Repeat("a{b:c}\n", 10_000) + "</style><p>" + korean, "문서"},
		{"text/html; charset=iso-2022-jp", "<p>\x1b$BF|K\\\x1b(B", "日本"},
		{"application/xml", `<?xml version="1.0" encoding="euc-kr"?><title>` + korean + `</title>`, "문서"},
	} {
		wantContains(t, mustRun(t, serve(t, page[0], page[1])), page[2])
	}
}

func TestWhatWasConvertedBeforeAStallIsKept(t *testing.T) {
	address := serveWith(t, func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/plain; charset=euc-kr")
		fmt.Fprint(writer, strings.Repeat(korean+"\n", 20_000))
		http.NewResponseController(writer).Flush()
		<-request.Context().Done()
	})
	got, err := Tool{MaxOutputBytes: 1 << 20}.Run(t.Context(), []byte(fmt.Sprintf(`{"url":%q,"idle_timeout_ms":300}`, address)))
	if err != nil || strings.Count(got, "문서") != 20_000 {
		t.Fatalf("got %d lines, %v", strings.Count(got, "문서"), err)
	}
}
