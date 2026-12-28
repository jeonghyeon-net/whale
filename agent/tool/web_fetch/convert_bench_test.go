package web_fetch

import (
	"bufio"
	"io"
	"net/url"
	"strings"
	"testing"
)

var ordinaryPage = strings.Repeat(`<div class="section" id="s1"><h2>Heading &amp; more</h2>
<p class="text">Some words of an ordinary paragraph, with a <a href="/wiki/Page_(name)" title="A page">link to it</a>, <code>code</code> and
a second line that goes on for a while so that text and markup are mixed as on a real page.</p>
<ul><li>first item</li><li>second <b>item</b></li></ul><script>if (a < b) { run("</div>") }</script>
<table><tr><th>name</th><th>value</th></tr><tr><td>one</td><td>1</td></tr></table><pre>func main() {
	print("hello")
}</pre></div>
`, 10_000)

func BenchmarkMarkdown(b *testing.B) {
	pages := map[string]string{
		"ordinary":    ordinaryPage,
		"divs":        strings.Repeat("<div>", 1_000_000),
		"lists":       strings.Repeat("<ul><li>a", 500_000),
		"cells":       strings.Repeat("<table><tr><td>", 300_000),
		"stray":       strings.Repeat("< <<", 1_000_000),
		"attributes":  "<a " + strings.Repeat("a=' ", 1_000_000),
		"scripts":     strings.Repeat("<script></scrip", 300_000),
		"comments":    strings.Repeat("<!--", 1_000_000),
		"ampersands":  strings.Repeat("&", 4_000_000),
		"openStrings": strings.Repeat(`<a href="`, 500_000),
	}
	for name, page := range pages {
		b.Run(name, func(b *testing.B) { convertRepeatedly(b, page) })
	}
}

func convertRepeatedly(b *testing.B, page string) {
	b.SetBytes(int64(len(page)))
	b.ReportAllocs()
	for b.Loop() {
		writeMarkdown(io.Discard, decoder{bufio.NewReader(strings.NewReader(page))}, &url.URL{Scheme: "https", Host: "site.test"})
	}
}
