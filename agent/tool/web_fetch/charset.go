package web_fetch

import (
	"bytes"
	"mime"
	"regexp"
	"strings"
)

var (
	metaCharset = regexp.MustCompile(`(?i)<meta[^>]*charset\s*=\s*["']?\s*([a-z0-9_:.-]+)`)
	xmlCharset  = regexp.MustCompile(`(?i)^\s*<\?xml[^>]*\sencoding\s*=\s*["']([a-z0-9_:.-]+)`)
)

func (p *page) charset() string {
	if bytes.HasPrefix(p.beginning, []byte("\xff\xfe")) || bytes.HasPrefix(p.beginning, []byte("\xfe\xff")) {
		return "utf-16"
	}
	_, parameters, _ := mime.ParseMediaType(p.response.Header.Get("Content-Type"))
	if parameters["charset"] != "" {
		return strings.ToLower(parameters["charset"])
	}
	if found := xmlCharset.FindSubmatch(p.beginning); found != nil {
		return strings.ToLower(string(found[1]))
	}
	if found := metaCharset.FindSubmatch(p.beginning); found != nil && p.isHTML() {
		return strings.ToLower(string(found[1]))
	}
	return ""
}

func isDecodable(charset string) bool {
	switch charset {
	case "", "utf-8", "utf8", "us-ascii", "ascii", "iso-8859-1", "iso8859-1", "latin1", "windows-1252", "cp1252":
		return true
	}
	return false
}
