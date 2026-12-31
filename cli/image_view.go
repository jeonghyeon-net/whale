package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"strings"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/session"
)

const (
	thumbnailPixels  = 800
	kittyChunk       = 4096
	maxSequenceBytes = 1_000_000
	shownImageWidth  = 36
)

func imagesIn(event loop.Event) []string {
	finished, ok := event.(loop.ToolFinished)
	if !ok || len(finished.Files) == 0 {
		return nil
	}
	terminal := currentTerminal()
	switch terminal {
	case kitty, ghostty, iTerm, wezTerm, mintty:
	default:
		return nil
	}
	columns, rows := windowSize()
	var lines []string
	for _, content := range finished.Files {
		lines = append(lines, imageLines(terminal, content.File, min(columns-6, shownImageWidth), rows-8)...)
	}
	return lines
}

func imageLines(terminal terminalKind, file session.File, maxColumns, maxRows int) []string {
	thumbnail, size := thumbnailOf(file.Data)
	columns, rows := imageCells(size, max(maxColumns, 8), max(maxRows, 4))
	switch terminal {
	case kitty, ghostty:
		return kittyImage(thumbnail, columns, rows)
	case iTerm, wezTerm, mintty:
		return iTermImage(thumbnail, columns, rows)
	}
	return nil
}

func thumbnailOf(content []byte) (encoded []byte, size image.Point) {
	original, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, {}
	}
	area := original.Bounds()
	step := 1 + max(area.Dx(), area.Dy())/thumbnailPixels
	small := image.NewNRGBA(image.Rect(0, 0, (area.Dx()+step-1)/step, (area.Dy()+step-1)/step))
	for index := range small.Rect.Dx() * small.Rect.Dy() {
		x, y := index%small.Rect.Dx(), index/small.Rect.Dx()
		small.Set(x, y, original.At(area.Min.X+x*step, area.Min.Y+y*step))
	}
	var output bytes.Buffer
	err = png.Encode(&output, small)
	if err != nil {
		return nil, {}
	}
	return output.Bytes(), area.Size()
}

func imageCells(size image.Point, maxColumns, maxRows int) (columns, rows int) {
	width, height := 2*max(size.X, 1), max(size.Y, 1)
	rows = max((maxColumns*height+width/2)/width, 1)
	if rows <= maxRows {
		return maxColumns, rows
	}
	return max((maxRows*width+height/2)/height, 1), maxRows
}

func iTermImage(content []byte, columns, rows int) []string {
	encoded := base64.StdEncoding.EncodeToString(content)
	if encoded == "" || len(encoded) > maxSequenceBytes {
		return nil
	}
	return {fmt.Sprintf("\x1b]1337;File=inline=1;size=%d;width=%d;height=%d;preserveAspectRatio=1:%s\a", len(content), columns, rows, encoded)}
}

func kittyImage(content []byte, columns, rows int) []string {
	if len(content) == 0 {
		return nil
	}
	encoded := base64.StdEncoding.EncodeToString(content)
	options := fmt.Sprintf("a=T,f=100,t=d,c=%d,r=%d,q=2,", columns, rows)
	var sequence strings.Builder
	for len(encoded) > 0 {
		chunk := encoded[:min(kittyChunk, len(encoded))]
		encoded = encoded[len(chunk):]
		fmt.Fprintf(&sequence, "\x1b_G%sm=%d;%s\x1b\\", options, amount(encoded != ""), chunk)
		options = ""
	}
	return {sequence.String() + "\r"}
}
