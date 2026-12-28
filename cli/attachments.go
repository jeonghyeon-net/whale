package main

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/session"
	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

type attachments struct {
	count   int
	content map[string]session.Content
	order   []string
	preview map[string][]string
}

var placeholder = regexp.MustCompile(`\[(Image|Pasted text) #\d+[^\]]*\]`)

func (a *attachments) add(kind, detail string, content session.Content) string {
	if a.content == nil {
		a.content = map[string]session.Content{}
	}
	a.count++
	name := fmt.Sprintf("[%s #%d%s]", kind, a.count, detail)
	a.content[name] = content
	a.order = append(a.order, name)
	return name
}

func (a *attachments) expand(text string) []session.Content {
	var images []session.Content
	for _, name := range placeholder.FindAllString(text, -1) {
		images = append(images, a.content[name])
	}
	images = slices.DeleteFunc(images, func(one session.Content) bool { return len(one.File.Data) == 0 })
	text = placeholder.ReplaceAllStringFunc(text, func(name string) string { return cmp.Or(a.content[name].Text, name) })
	return append([]session.Content{{Text: text}}, images...)
}

func (c *chat) paste(text string) {
	if c.handlePaths(text) {
		return
	}
	_, rows := windowSize()
	lines := strings.Count(text, "\n") + 1
	if lines > rows/3 {
		text = c.attached.add("Pasted text", fmt.Sprintf(" +%d lines", lines), {Text: clean(text)})
	}
	c.edit({name: keyText, text: text})
}

var imageEndings = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}

func imagePath(home, text string) (path string, isImage bool) {
	path, info, ok := localFilePath(home, "/", text)
	if !ok || !info.Mode().IsRegular() || !slices.Contains(imageEndings, strings.ToLower(filepath.Ext(path))) || strings.Contains(path, "\n") {
		return "", false
	}
	return path, true
}

func (c *chat) pasteFromClipboard() {
	if c.lead != nil && !c.lead.ReadsImages() {
		route := c.lead.Route().Path()
		go func() {
			text, err := readClipboardText()
			if err == nil && text != "" {
				c.update(func() { c.paste(text) })
				return
			}
			if _, imageErr := readClipboardImage(); imageErr == nil {
				c.update(func() { c.feed.fail(errors.New(trf("clipboard_no_image_model_fmt", route))) })
				return
			}
			c.update(func() { c.feed.fail(errors.New(tr("clipboard_empty"))) })
		}()
		return
	}
	c.attachImage(readClipboardImage, func() {
		text, err := readClipboardText()
		c.update(func() { c.pasteText(text, err) })
	})
}

func (c *chat) pasteText(text string, err error) {
	if err != nil || text == "" {
		c.feed.fail(errors.New(tr("clipboard_empty")))
		return
	}
	c.paste(text)
}

func (c *chat) attachImage(read func() ([]byte, error), otherwise func()) {
	c.attachImageNamed("", read, otherwise)
}

func (c *chat) attachImageNamed(name string, read func() ([]byte, error), otherwise func()) {
	if c.lead != nil && !c.lead.ReadsImages() {
		if otherwise != nil {
			go otherwise()
			return
		}
		c.feed.fail(errors.New(trf("clipboard_no_image_model_fmt", c.lead.Route().Path())))
		return
	}
	go c.readImage(name, read, otherwise)
}

func (c *chat) readImage(name string, read func() ([]byte, error), otherwise func()) {
	data, err := read()
	if err != nil && otherwise != nil {
		otherwise()
		return
	}
	picture, prepareErr := read_image.Prepare(data)
	image := session.File{MediaType: session.MediaType(picture.MediaType), Data: picture.Content}
	c.update(func() { c.insertImage(image, errors.Join(err, prepareErr), name) })
}

func (c *chat) insertImage(image session.File, err error, label string) {
	if err != nil {
		c.feed.fail(err)
		return
	}
	name := c.attached.add("Image", "", {File: image})
	c.attached.previewImage(name, label, image)
	c.edit({name: keyText, text: name + " "})
}
