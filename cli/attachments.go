package main

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

type attachment struct {
	content session.Content
	caption string
}

type attachments struct {
	count int
	named map[string]attachment
}

var placeholder = regexp.MustCompile(`\[(Image|Pasted text) #\d+[^\]]*\]`)

func (a *attachments) add(kind, detail string, added attachment) string {
	if a.named == nil {
		a.named = map[string]attachment{}
	}
	a.count++
	name := fmt.Sprintf("[%s #%d%s]", kind, a.count, detail)
	a.named[name] = added
	return name
}

func (a *attachments) expand(text string) []session.Content {
	var images []session.Content
	for _, name := range placeholder.FindAllString(text, -1) {
		images = append(images, a.named[name].content)
	}
	images = slices.DeleteFunc(images, func(one session.Content) bool { return len(one.File.Data) == 0 })
	text = placeholder.ReplaceAllStringFunc(text, func(name string) string { return cmp.Or(a.named[name].content.Text, name) })
	return append([]session.Content{{Text: text}}, images...)
}

func (a *attachments) captions(text string, columns int) []string {
	var lines []string
	for _, name := range placeholder.FindAllString(text, -1) {
		lines = append(lines, a.named[name].caption)
	}
	lines = slices.DeleteFunc(lines, func(line string) bool { return line == "" })
	return hang(dim.paintAll(cutAll(lines, columns-replyWidth)), "  ", "  ")
}

func cutAll(lines []string, columns int) []string {
	for index, line := range lines {
		lines[index] = cut(line, columns)
	}
	return lines
}

func (c *chat) paste(text string) {
	if c.insertDropped(text) {
		return
	}
	columns, rows := windowSize()
	if lines := len(wrapLines(clean(text), columns)); lines > rows/3 {
		text = c.attached.add("Pasted text", fmt.Sprintf(" +%d lines", lines), {content: {Text: clean(text)}})
	}
	c.insert(text)
}

func (c *chat) pasteText(text string, err error) {
	if errors.Is(err, errNoClipboard) {
		c.feed.fail(errors.New(say.clipboardReadFailed))
		return
	}
	if err != nil || text == "" {
		c.feed.fail(errors.New(say.clipboardEmpty))
		return
	}
	c.paste(text)
}

func (c *chat) pasteFromClipboard(prefersText bool) {
	text, textProblem := readClipboardText()
	content, err := readClipboardImage()
	if err != nil || prefersText && text != "" {
		c.update(func() { c.pasteText(text, textProblem) })
		return
	}
	c.attachImage("", content)
}

func (c *chat) attachImage(fileName string, content []byte) {
	picture, err := read_image.Prepare(content)
	caption := strings.TrimPrefix(fmt.Sprintf("%s · %d×%d", clean(fileName), picture.Size.X, picture.Size.Y), " · ")
	image := session.File{MediaType: session.MediaType(picture.MediaType), Data: picture.Content}
	c.update(func() { c.insertImage({content: {File: image}, caption: caption}, err) })
}

func (c *chat) insertImage(added attachment, err error) {
	if !c.readsImages() {
		err = fmt.Errorf(say.clipboardNoImageModel, c.lead.Route().Path())
	}
	if err != nil {
		c.feed.fail(err)
		return
	}
	c.insert(c.attached.add("Image", "", added) + " ")
}

func (c *chat) readsImages() bool { return c.lead == nil || c.lead.ReadsImages() }
