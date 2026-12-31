package main

import (
	"cmp"
	"context"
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

func (a *attachments) forget(text string) {
	if len(a.named) == 0 {
		return
	}
	for _, name := range placeholder.FindAllString(text, -1) {
		delete(a.named, name)
	}
	if len(a.named) == 0 {
		a.named = nil
	}
}

func (a *attachments) retain(texts ...string) {
	if len(a.named) == 0 {
		return
	}
	for name := range a.named {
		used := false
		for _, text := range texts {
			if strings.Contains(text, name) {
				used = true
				break
			}
		}
		if !used {
			delete(a.named, name)
		}
	}
	if len(a.named) == 0 {
		a.named = nil
	}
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
	c.pasteFromClipboardContext(context.Background(), prefersText)
}

func (c *chat) pasteFromClipboardContext(ctx context.Context, prefersText bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	c.pasteFromClipboardWithContext(ctx, prefersText,
		func() (string, error) { return readClipboardTextContext(ctx) },
		func() ([]byte, error) { return readClipboardImageContext(ctx) })
}

func (c *chat) pasteFromClipboardWith(prefersText bool, readText func() (string, error), readImage func() ([]byte, error)) {
	c.pasteFromClipboardWithContext(context.Background(), prefersText, readText, readImage)
}

func (c *chat) pasteFromClipboardWithContext(ctx context.Context, prefersText bool, readText func() (string, error), readImage func() ([]byte, error)) {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	text, textProblem := readText()
	if ctx.Err() != nil {
		return
	}
	if prefersText && text != "" {
		c.update(func() { c.pasteText(text, textProblem) })
		return
	}
	content, err := readImage()
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		c.update(func() { c.pasteText(text, textProblem) })
		return
	}
	c.attachImageContext(ctx, "", content)
}

func (c *chat) attachImage(fileName string, content []byte) {
	c.attachImageContext(context.Background(), fileName, content)
}

func (c *chat) attachImageContext(ctx context.Context, fileName string, content []byte) {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	picture, err := read_image.PrepareContext(ctx, content)
	if ctx.Err() != nil {
		return
	}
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
