package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
)

var (
	shellWord    = regexp.MustCompile(`(?:[^\s'"\\]|\\.|'[^']*'|"(?:[^"\\]|\\.)*")+`)
	shellQuoting = regexp.MustCompile(`'[^']*'|"(?:[^"\\]|\\.)*"|\\.`)
	escaped      = regexp.MustCompile(`\\(.)`)
	imageEndings = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}
)

const maxAttachmentBytes = 20 << 20

func droppedPaths(home, text string) []string {
	text = strings.TrimSpace(text)
	if path, exists := existingPath(home, text); exists {
		return {path}
	}
	words, areAll := shellWord.FindAllString(text, -1), true
	for index := 0; areAll && index < len(words); index++ {
		words[index], areAll = existingPath(home, shellQuoting.ReplaceAllStringFunc(words[index], unquoted))
	}
	if !areAll {
		return nil
	}
	return words
}

func unquoted(part string) string {
	switch part[0] {
	case '\'':
		return part[1 : len(part)-1]
	case '"':
		return escaped.ReplaceAllString(part[1:len(part)-1], "$1")
	}
	return part[1:]
}

func existingPath(home, text string) (path string, exists bool) {
	if rest, isAtHome := strings.CutPrefix(text, "~/"); isAtHome {
		text = filepath.Join(home, rest)
	}
	if address, err := url.Parse(text); err == nil && address.Scheme == "file" {
		text = address.Path
	}
	isCommandLike := strings.LastIndexByte(text, '/') == 0
	if !filepath.IsAbs(text) || isCommandLike {
		return "", false
	}
	_, err := os.Stat(text)
	return filepath.Clean(text), err == nil
}

func (c *chat) insertDropped(text string) (wasPath bool) {
	paths := droppedPaths(c.launch.options.Home, text)
	for _, path := range paths {
		c.insertPath(path)
	}
	return len(paths) > 0
}

func (c *chat) insertPath(path string) {
	info, err := os.Stat(path)
	isFolder := err == nil && info.IsDir()
	if !isFolder && slices.Contains(imageEndings, strings.ToLower(filepath.Ext(path))) {
		c.startAttachment(func(ctx context.Context) { c.attachImageFileContext(ctx, path) })
		return
	}
	c.insert(reference(shortPath(c.launch.options.Home, path), isFolder) + " ")
}

func (c *chat) attachImageFile(path string) {
	c.attachImageFileContext(context.Background(), path)
}

func (c *chat) attachImageFileContext(ctx context.Context, path string) {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	content, err := readAttachmentFileContext(ctx, path, maxAttachmentBytes)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		c.update(func() { c.feed.fail(err) })
		return
	}
	if ctx.Err() != nil {
		return
	}
	c.attachImageContext(ctx, filepath.Base(path), content)
}

func readAttachmentFile(path string, limit int64) ([]byte, error) {
	return readAttachmentFileContext(context.Background(), path, limit)
}

func readAttachmentFileContext(ctx context.Context, path string, limit int64) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", filepath.Base(path))
	}
	// O_NONBLOCK keeps a path that becomes a FIFO between Stat and Open from
	// blocking before the fstat below can reject it.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", filepath.Base(path))
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s is too large to attach (limit %d bytes)", filepath.Base(path), limit)
	}
	content := make([]byte, 0, min(int(info.Size()), 1<<20))
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		read, readErr := file.Read(buffer)
		if read > 0 {
			if int64(len(content))+int64(read) > limit {
				return nil, fmt.Errorf("%s is too large to attach (limit %d bytes)", filepath.Base(path), limit)
			}
			content = append(content, buffer[:read]...)
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return nil, readErr
		}
	}
	return content, nil
}
