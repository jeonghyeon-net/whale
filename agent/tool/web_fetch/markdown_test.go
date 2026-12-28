package web_fetch

import (
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	for _, page := range [][2]string{
		{"<title> A &amp;\n B </title><h1>Top</h1><p>one\n  two<p>three", "Title: A & B\n\n# Top\n\none two\n\nthree"},
		{"<div>a</div><div><div>b</div></div>c<br>d<br><br>e", "a\nb\nc\nd\n\ne"},
		{"a&nbsp;b &lt;p&gt; 1 < 2 &unknown; <3", "a b <p> 1 < 2 &unknown; <3"},
		{"10<sup>6</sup> <sup>x</sup>", "10^6 x"},
		{"<hr hidden><br aria-hidden=true>text<div style='Display : none'>x<div>y</div></div>", "text"},
		{"<blockquote>a<p>b</p></blockquote>c", "> a\n\n> b\n\nc"},
		{"\ufeff<title>A</title>b", "Title: A\n\nb"},
		{"<ol start=3><li>c<li>d</ol>", "3. c\n4. d"},
		{`<div hidden id="S:0">a</div><div role=tabpanel hidden>b</div><p hidden=until-found>c</p><div hidden>d</div>`, "a\nb\n\nc"},
	} {
		wantMarkdown(t, page)
	}
}

func TestMarkdownLinks(t *testing.T) {
	for _, page := range [][2]string{
		{`<a href="/x?a=1&amp;copy=2"> go </a>there`, "[go](https://site.test/x?a=1&copy=2) there"},
		{`<a href=b>x</a>, <a href="//o.test">y</a>`, "[x](https://site.test/docs/b), [y](https://o.test)"},
		{`<a href="#top">up</a> <a href="javascript:x()">run</a> <a href="/x"><i></i></a>`, "up run"},
		{`<a href="/card"><div><h3>Name</h3><p>about</p></div></a>`, "### [Name](https://site.test/card)\n\nabout"},
		{`<a href="/a">one<a href="/b">two`, "[one](https://site.test/a)[two](https://site.test/b)"},
		{`<base href="https://other.test/d/"><a href="x">y</a>`, "[y](https://other.test/d/x)"},
		{`<img src=a.png alt="A cat"><img src=b.png><img src="data:x" alt=no>`, "![A cat](https://site.test/docs/a.png)"},
	} {
		wantMarkdown(t, page)
	}
}

func TestMarkdownCode(t *testing.T) {
	for _, page := range [][2]string{
		{"use <code>go <b>test</b></code>.", "use `go test`."},
		{"<code>a <a href=/x>b</a></code><code></code>", "`a` [`b`](https://site.test/x)"},
		{"<pre>\n  if a {\n\n\t&lt;b&gt;\n  }\n</pre>after", "```\n  if a {\n\n\t<b>\n  }\n```\n\nafter"},
		{"<pre><code><div>a</div><div>b</div>c<br>d</code></pre>", "```\na\nb\nc\nd\n```"},
		{"<pre></pre>x<pre>open", "x\n\n```\nopen\n```"},
	} {
		wantMarkdown(t, page)
	}
}

func TestMarkdownLists(t *testing.T) {
	for _, page := range [][2]string{
		{"<ul><li>a<ol><li>b<li><p>c</p>d</ol><li></li></ul>e", "- a\n  1. b\n  2. c\n\n    d\n\ne"},
		{"<li>a</li><li><h2>b</h2></li></ul></ul>c", "- a\n- ## b\n\nc"},
		{"<ul><li>a<pre>x</pre></ul>", "- a\n\n  ```\nx\n```"},
	} {
		wantMarkdown(t, page)
	}
}

func TestMarkdownTables(t *testing.T) {
	for _, page := range [][2]string{
		{"<table><tr><th>a<th>b<tr><td>1|2<td><p>x</p><p>y</p><tr><td>", "| a | b |\n| --- | --- |\n| 1\\|2 | x y |"},
		{"<table><tr><td><td>1<td><td>2<td></tr><tr><td></table>z", "| | 1 | | 2 | |\n\nz"},
		{"<table><tr><td>a<table><tr><td>b<td>c</table><td>d</table>", "| a |\n\n| b | c |\n\n| d |"},
		{"<table><tr><td><pre>1\n2</pre><td><h2>x</h2></table>", "```\n1\n2\n```\n\n## x"},
	} {
		wantMarkdown(t, page)
	}
}

func TestMarkdownSkipsWhatIsNotContent(t *testing.T) {
	for _, page := range [][2]string{
		{"<script>if (a</b) { '<p>x</p>' }</SCRIPT >a<style>p{}</style><noscript><p>n</noscript>b", "ab"},
		{"<svg><title>x</title><svg/><path d='>'></svg>a<nav><nav>x</nav>y</nav><i>b</i><template><p>x</template>", "ab"},
		{"<!-- <p>x</p> > --><!DOCTYPE html><?xml x?><![CDATA[x]]><!-->a</ >b</3>", "ab"},
		{`<p title="a>b" data-x='"<p>' class=don't>a</p><p x=">open`, "a"},
		{"a<div hidden><script>'<div>'</script>x</div>b<p hidden>c", "a\nb\n\nc"},
		{"<header><nav><nav>x</nav><div>y</div></header>after an unclosed nav", "after an unclosed nav"},
		{"a<script>unclosed <p>x", "a"},
		{"a<", "a<"},
		{"a<b", "a"},
		{"a</", "a"},
		{"", ""},
	} {
		wantMarkdown(t, page)
	}
}

func wantMarkdown(t *testing.T, page [2]string) {
	t.Helper()
	if got := markdown(t, page[0]); got != page[1] {
		t.Errorf("%q\n got %q\nwant %q", page[0], got, page[1])
	}
}

func TestMarkdownJoinsWhatTheBufferSplits(t *testing.T) {
	for length := bufferBytes - 12; length < bufferBytes+3; length++ {
		start := strings.Repeat("x", length)
		wantEnd(t, start+` word&amp;word <a title="`+start+`" href="/a">link</a>`, "x word&word [link](https://site.test/a)")
		wantEnd(t, start+"<script>"+start+"</script><!--"+start+"-->end", "xend")
	}
}

func wantEnd(t *testing.T, source, want string) {
	t.Helper()
	if got := markdown(t, source); !strings.HasSuffix(got, want) {
		t.Fatalf("got %q, want %q", got[max(len(got)-60, 0):], want)
	}
}
