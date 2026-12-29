package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func picture(t *testing.T, width, height int) session.File {
	t.Helper()
	drawn := image.NewNRGBA(image.Rect(0, 0, width, height))
	for index := range width * height {
		drawn.Set(index%width, index/width, color.NRGBA{byte(index * 7919), byte(index * 104729), byte(index * 31), 255})
	}
	var output bytes.Buffer
	if err := png.Encode(&output, drawn); err != nil {
		t.Fatal(err)
	}
	return {MediaType: "image/png", Data: output.Bytes()}
}

func TestImagesAreShownWhereTheTerminalCan(t *testing.T) {
	small, large := picture(t, 120, 80), picture(t, 2000, 500)
	shown := strings.Join(imageLines(iTerm, small, 28, 20), "")
	want(t, strings.HasPrefix(shown, "\x1b]1337;File=inline=1;size="), true)
	want(t, strings.Contains(shown, "width=28;height=9;preserveAspectRatio=1:"), true)
	shown = strings.Join(imageLines(kitty, large, 28, 20), "")
	want(t, strings.HasPrefix(shown, "\x1b_Ga=T,f=100,t=d,c=28,r=4,q=2,m=1;"), true)
	want(t, strings.HasSuffix(shown, "\x1b\\\r"), true)
	want(t, strings.Count(shown, "m=0;"), 1)
	want(t, len(imageLines(appleTerminal, small, 28, 20)), 0)
	want(t, len(imageLines(kitty, {Data: []byte("broken")}, 28, 20)), 0)
}

func TestImagesKeepTheirShape(t *testing.T) {
	for _, one := range []struct{ size, cells image.Point }{
		{image.Pt(1080, 1080), image.Pt(28, 14)}, {image.Pt(100, 1000), image.Pt(4, 20)}, {image.Pt(1000, 1), image.Pt(28, 1)},
	} {
		columns, rows := imageCells(one.size, 28, 20)
		want(t, image.Pt(columns, rows), one.cells)
	}
}
