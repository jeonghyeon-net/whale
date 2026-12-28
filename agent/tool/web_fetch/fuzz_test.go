package web_fetch

import (
	"strings"
	"testing"
)

func FuzzMarkdown(f *testing.F) {
	f.Add(ordinaryPage[:1000], uint8(0))
	f.Add("<table><tr><td><ul><li><pre><a href=x><code>x</table></ul></pre><blockquote>&amp;&#x1;<![CDATA[", uint8(20))
	f.Add("<nav><div></nav><title>a</title><img alt='&lt;' src=//x><svg><p hidden></svg></header>", uint8(40))
	f.Fuzz(func(t *testing.T, page string, distance uint8) {
		page = strings.ToValidUTF8(page, "")
		whole := markdown(t, page)
		padding := strings.Repeat(" ", bufferBytes-int(distance))
		wantText(t, markdown(t, padding+page), whole)
		wantText(t, strings.ToValidUTF8(whole, "?"), whole)
	})
}
