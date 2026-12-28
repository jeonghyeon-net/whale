package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDroppedOtherFilesBecomeReferences(t *testing.T) {
	home, directory := t.TempDir(), t.TempDir()
	path := filepath.Join(directory, "my notes.txt")
	if err := os.WriteFile(path, []byte("notes"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := &chat{changed: make(chan struct{}, 1)}
	c.launch.options.Home, c.launch.options.Directory = home, directory
	escaped := strings.ReplaceAll(path, " ", `\ `)
	if !c.handlePaths(escaped) {
		t.Fatal("file path was not handled")
	}
	if got := c.editor.String(); !strings.Contains(got, `@"`) || !strings.Contains(got, "my notes.txt") {
		t.Fatalf("got %q", got)
	}
}

func TestTypedDroppedPathKeepsTextBeforeIt(t *testing.T) {
	home, directory := t.TempDir(), t.TempDir()
	path := filepath.Join(directory, "plain.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := &chat{changed: make(chan struct{}, 1)}
	c.launch.options.Home, c.launch.options.Directory = home, directory
	c.editor.set("check ")
	c.edit(key{name: keyText, text: strings.ReplaceAll(path, " ", `\ `) + " "})
	if got := c.editor.String(); !strings.HasPrefix(got, "check @") || !strings.Contains(got, "plain.txt") {
		t.Fatalf("got %q", got)
	}
}

func TestPastingImagePathAttachesWithTerminalPreview(t *testing.T) {
	home, directory := t.TempDir(), t.TempDir()
	path := filepath.Join(directory, "picture.png")
	var content bytes.Buffer
	picture := image.NewRGBA(image.Rect(0, 0, 2, 2))
	picture.Set(0, 0, color.RGBA{255, 0, 0, 255})
	picture.Set(1, 0, color.RGBA{0, 255, 0, 255})
	picture.Set(0, 1, color.RGBA{0, 0, 255, 255})
	picture.Set(1, 1, color.RGBA{255, 255, 0, 255})
	if err := png.Encode(&content, picture); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	c := &chat{changed: make(chan struct{}, 1)}
	c.launch.options.Home, c.launch.options.Directory = home, directory
	c.paste(path)
	deadline := time.Now().Add(3 * time.Second)
	for {
		c.mutex.Lock()
		text := c.editor.String()
		c.mutex.Unlock()
		if strings.Contains(text, "[Image #1]") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("image was not attached, editor %q", text)
		}
		time.Sleep(10 * time.Millisecond)
	}
	preview := c.attached.previewLines(c.editor.String(), 80)
	if len(preview) != 1 {
		t.Fatalf("missing preview: %v", preview)
	}
	all := strings.Join(preview, "\n")
	if !strings.Contains(all, "picture.png") || !strings.Contains(all, "2×2") || strings.Contains(all, "▀") || strings.Contains(all, "\x1b[38;5;") {
		t.Fatalf("unexpected preview %q", all)
	}
}
