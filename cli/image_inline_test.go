package main

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 120, 80))); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func largePNG(t *testing.T) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 128, 128))
	state := uint32(12345)
	for index := 0; index < len(picture.Pix); index += 4 {
		state = state*1664525 + 1013904223
		picture.Pix[index] = byte(state >> 24)
		picture.Pix[index+1] = byte(state >> 16)
		picture.Pix[index+2] = byte(state >> 8)
		picture.Pix[index+3] = 255
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, picture); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func isolateImageEnv(t *testing.T) {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("LC_TERMINAL", "")
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("GHOSTTY_RESOURCES_DIR", "")
	t.Setenv("WEZTERM_EXECUTABLE", "")
}

func TestItermInlineImage(t *testing.T) {
	isolateImageEnv(t)
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	lines := inlineImageLines(tinyPNG(t), 28, 20)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "\x1b]1337;File=inline=1;") ||
		!strings.Contains(lines[0], "width=28;height=") || !strings.Contains(lines[0], "preserveAspectRatio=1:") ||
		!strings.HasSuffix(lines[0], "\a") {
		t.Fatalf("unexpected iTerm2 inline lines: %q", lines)
	}
}

func TestKittyInlineImageChunks(t *testing.T) {
	isolateImageEnv(t)
	t.Setenv("KITTY_WINDOW_ID", "1")
	lines := inlineImageLines(largePNG(t), 28, 20)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "\x1b_Ga=T,f=100,t=d,c=28,r=14,q=2,m=1;") ||
		!strings.HasSuffix(lines[0], "\x1b\\\r") {
		t.Fatalf("unexpected kitty inline lines (%d lines)", len(lines))
	}
	// The embedded illustration is large enough to need multiple chunks; the
	// first chunk must announce more data and a continuation must finish it.
	if !strings.Contains(lines[0], "m=1;") || !strings.Contains(lines[0], "\x1b_Gm=0;") {
		t.Fatalf("kitty image was not chunked correctly")
	}
}

func TestUnsupportedTerminalDoesNotEmitImage(t *testing.T) {
	isolateImageEnv(t)
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	if lines := inlineImageLines(tinyPNG(t), 28, 20); len(lines) != 0 {
		t.Fatalf("unsupported terminal got image lines: %q", lines)
	}
}

func TestImageCellsPreserveAspect(t *testing.T) {
	columns, rows := imageCells(1080, 1080, 28, 20)
	if columns != 28 || rows != 14 {
		t.Fatalf("square got %dx%d", columns, rows)
	}
	columns, rows = imageCells(960, 640, 36, 22)
	if columns != 36 || rows != 12 {
		t.Fatalf("landscape got %dx%d", columns, rows)
	}
}
