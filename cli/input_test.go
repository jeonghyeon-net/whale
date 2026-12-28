package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func TestReferencesAreCompleted(t *testing.T) {
	directory := t.TempDir()
	os.MkdirAll(filepath.Join(directory, "source code/deep"), 0o700)
	os.WriteFile(filepath.Join(directory, "source code/deep/a.go"), nil, 0o600)
	os.WriteFile(filepath.Join(directory, "한글.md"), nil, 0o600)
	os.WriteFile(filepath.Join(directory, ".hidden"), nil, 0o600)
	c := &chat{}
	c.launch.options.Directory = directory
	c.edit({name: keyText, text: "봐줘 @"})
	want(t, len(c.suggested.choices), 2)
	for range 3 {
		c.acceptSuggestion()
	}
	want(t, c.editor.String(), `봐줘 @"source code/deep/a.go" `)
	c.edit({name: keyText, text: "@한"})
	c.acceptSuggestion()
	want(t, strings.HasSuffix(c.editor.String(), "a.go\" @한글.md "), true)
}

func TestCommandsAreCompletedAndMovedThrough(t *testing.T) {
	c := &chat{}
	c.edit({name: keyText, text: "/mo"})
	want(t, c.suggested.choices[0].label, "/model")
	c.editor.set("/")
	c.suggested = c.suggest()
	c.move({name: keyDown})
	c.acceptSuggestion()
	want(t, c.editor.String(), "/effort ")
}

func TestAttachmentsTravelWithTheirPlaceholder(t *testing.T) {
	var attached attachments
	picture := session.Content{File: {MediaType: "image/png", Data: []byte("x")}}
	first, second := attached.add("Image", "", picture), attached.add("Pasted text", " +2 lines", {Text: "a\nb"})
	content := attached.expand("see " + first + " and " + second + " not [Image #9]")
	want(t, len(content), 2)
	want(t, content[0].Text, "see [Image #1] and a\nb not [Image #9]")
	typed := &editor{}
	typed.set("x " + first)
	typed.press({name: keyBackspace})
	want(t, typed.String(), "x ")
}

func TestDroppedImageFilesAreRecognized(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my shot.png")
	var content bytes.Buffer
	png.Encode(&content, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	os.WriteFile(path, content.Bytes(), 0o600)
	for _, dropped := range []string{path, "'" + path + "' ", strings.ReplaceAll(path, " ", `\ `), "file://" + strings.ReplaceAll(path, " ", "%20")} {
		found, isImage := imagePath("/home", dropped)
		want(t, isImage, true)
		want(t, found, path)
	}
	_, isImage := imagePath("/home", "look at a.png")
	want(t, isImage, false)
}

func TestHistoryBelongsToItsDirectory(t *testing.T) {
	home := t.TempDir()
	saveHistory(home, "/a", "one\ntwo")
	saveHistory(home, "/b", "other")
	texts, err := readHistory(home, "/a")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, texts, "one\ntwo")
}
