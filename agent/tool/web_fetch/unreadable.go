package web_fetch

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (p *page) unreadable() string {
	if len(p.beginning) == 0 {
		return "[The answer is empty.]"
	}
	if compression := p.response.Header.Get("Content-Encoding"); compression != "" && !strings.EqualFold(compression, "identity") {
		return fmt.Sprintf("[The answer is compressed with %.40q, which web_fetch cannot read. Download it with curl --compressed.]", compression)
	}
	if kind := http.DetectContentType(p.beginning); !strings.HasPrefix(kind, "text/") {
		return fmt.Sprintf("[Not text: %s%s. Download it with curl to use it.]", kind, p.size())
	}
	if charset := p.charset(); !isDecodable(charset) && !isUTF8(p.beginning) {
		return fmt.Sprintf("[The text is encoded as %.40q, which web_fetch cannot decode. Download it with curl and convert it with iconv.]", charset)
	}
	return ""
}

func (p *page) size() string {
	if p.response.ContentLength < 0 {
		return ""
	}
	return fmt.Sprintf(", %d bytes", p.response.ContentLength)
}

func isUTF8(beginning []byte) bool {
	for startsWithLetter(beginning) {
		_, size := utf8.DecodeRune(beginning)
		beginning = beginning[size:]
	}
	return !utf8.FullRune(beginning)
}

func startsWithLetter(text []byte) bool {
	letter, size := utf8.DecodeRune(text)
	return letter != utf8.RuneError || size > 1
}
