package web_fetch

import (
	"html"
	"io"
	"net/url"
	"strings"
)

const byteOrderMark = "\ufeff"

type converter struct {
	scanner
	writer
	base *url.URL
}

func writeMarkdown(target io.Writer, source io.Reader, base *url.URL) (hasText bool) {
	c := &converter{scanner: {source: source}, writer: {target: target}, base: base}
	for c.hasMore() && c.err == nil {
		c.addText(html.UnescapeString(strings.ReplaceAll(c.takeText(), byteOrderMark, "")))
		c.addTag(c.takeTag())
	}
	c.finish()
	return c.hasText
}

func (c *converter) addTag(tag tag) {
	switch {
	case tag.isEnd:
		c.closeTag(tag.name)
	case !tag.isSelfClosed && isSkipped(tag):
		c.breakLines(linesAround(tag.name))
		c.skipElement(tag.name)
	default:
		c.openTag(tag)
	}
}

func isSkipped(tag tag) bool {
	switch tag.name {
	case "template", "svg", "object", "nav", "select":
		return true
	case "html", "body", "p", "li", "dt", "dd", "tr", "td", "th", "thead", "tbody", "tfoot", "option",
		"img", "input", "br", "hr", "link", "meta", "source", "track", "wbr", "embed", "area", "base", "col":
		return false
	}
	return tag.isHidden && !tag.isShownLater && !isRawText(tag.name)
}

func (c *converter) openTag(tag tag) {
	switch tag.name {
	case "title":
		c.addTitle(tag.rawText)
	case "base":
		c.setBase(tag.address)
	case "a":
		c.startLink(c.resolve(tag.address))
	case "img":
		c.addImage(tag.alternative, c.resolve(tag.source))
	case "code", "kbd", "samp", "tt":
		c.startCode()
	case "pre":
		c.startPreformatted()
	case "ul", "ol":
		c.startList(tag.name == "ol", tag.start)
	case "li":
		c.startItem()
	case "blockquote":
		c.startQuote()
	case "table":
		c.startTable()
	case "tr":
		c.startRow()
	case "td", "th":
		c.startCell(tag.name == "th")
	case "h1", "h2", "h3", "h4", "h5", "h6":
		c.startHeading(int(tag.name[1] - '0'))
	case "br":
		c.addLineBreak()
	case "sup":
		c.startSuperscript()
	default:
		c.breakLines(linesAround(tag.name))
	}
}

func (c *converter) closeTag(name string) {
	switch name {
	case "a":
		c.endLink()
	case "code", "kbd", "samp", "tt":
		c.endCode()
	case "pre":
		c.endPreformatted()
	case "ul", "ol":
		c.endList()
	case "li":
		c.endItem()
	case "blockquote":
		c.endQuote()
	case "table":
		c.endTable()
	case "tr":
		c.endRow()
		c.breakLines(1)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		c.endHeading()
	default:
		c.breakLines(linesAround(name))
	}
}

func linesAround(name string) int {
	switch name {
	case "p", "hr", "dl", "section", "article", "main", "header", "footer", "aside", "figure", "details", "form", "fieldset":
		return 2
	case "div", "dt", "dd", "caption", "figcaption", "summary", "address", "option", "center", "legend":
		return 1
	}
	return 0
}

func (c *converter) addTitle(raw string) {
	if c.hasText {
		return
	}
	c.addText(html.UnescapeString("Title: " + raw))
	c.breakLines(2)
	c.hasText = false
}

func (c *converter) setBase(address string) {
	if base, err := c.base.Parse(address); err == nil {
		c.base = base
	}
}

func (c *converter) resolve(address string) string {
	address = strings.TrimSpace(address)
	if address == "" || address[0] == '#' {
		return ""
	}
	resolved, err := c.base.Parse(address)
	if err != nil || !isWeb(resolved) {
		return ""
	}
	return resolved.String()
}
