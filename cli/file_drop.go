package main

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	shellWord    = regexp.MustCompile(`(?:[^\s'"\\]|\\.|'[^']*'|"(?:[^"\\]|\\.)*")+`)
	shellQuoting = regexp.MustCompile(`'[^']*'|"(?:[^"\\]|\\.)*"|\\.`)
	escaped      = regexp.MustCompile(`\\(.)`)
	imageEndings = []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}
)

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
		go c.attachImageFile(path)
		return
	}
	c.insert(reference(shortPath(c.launch.options.Home, path), isFolder) + " ")
}

func (c *chat) attachImageFile(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		c.update(func() { c.feed.fail(err) })
		return
	}
	c.attachImage(filepath.Base(path), content)
}
