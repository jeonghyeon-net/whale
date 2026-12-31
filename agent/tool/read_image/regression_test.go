package read_image

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOversizedFileIsRefusedBeforeReading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge.png")
	if err := os.WriteFile(path, []byte("\x89PNG\r\n\x1a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, mostFileBytes+1); err != nil {
		t.Fatal(err)
	}
	if _, err := readPicture(path); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("got %v, want a too large error", err)
	}
}

func pngHeader(width, height uint32) []byte {
	const signature = "\x89PNG\r\n\x1a\n"
	data := make([]byte, 13)
	binary.BigEndian.PutUint32(data[0:], width)
	binary.BigEndian.PutUint32(data[4:], height)
	data[8] = 8 // bit depth
	data[9] = 2 // truecolor
	header := append([]byte("IHDR"), data...)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	checksum := make([]byte, 4)
	binary.BigEndian.PutUint32(checksum, crc32.ChecksumIEEE(header))
	return bytes.Join([][]byte{[]byte(signature), length, header, checksum}, nil)
}

func TestHugeImageDimensionsAreRefusedWithoutOverflow(t *testing.T) {
	for _, size := range []image.Point{
		{X: 6000, Y: 6000},
		{X: 60000, Y: 60000},
		{X: 0x7fffffff, Y: 0x7fffffff},
	} {
		_, err := Prepare(pngHeader(uint32(size.X), uint32(size.Y)))
		if err == nil {
			t.Fatalf("%v was accepted", size)
		}
		if size.X == 6000 && !strings.Contains(err.Error(), "too large") {
			t.Fatalf("%v: got %v, want a too large error", size, err)
		}
	}
}

func TestReadImageHonorsCanceledContext(t *testing.T) {
	directory := writeImage(t, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, files, err := Tool{Directory: directory}.RunWithFiles(ctx, []byte(`{"file_path":"a.png"}`))
	if !errors.Is(err, context.Canceled) || files != nil {
		t.Fatalf("got files %v and error %v, want context.Canceled", files, err)
	}
}

func referenceRedraw(original image.Image, turn turn) *image.RGBA {
	size := turn.size(original.Bounds().Size())
	shown := fitted(size)
	drawn := image.NewRGBA(image.Rectangle{Max: shown})
	for index := range shown.X * shown.Y {
		x, y := index%shown.X, index/shown.X
		area := image.Rect(x*size.X/shown.X, y*size.Y/shown.Y, (x+1)*size.X/shown.X, (y+1)*size.Y/shown.Y)
		area = turn.area(area, size).Add(original.Bounds().Min)
		var red, green, blue, alpha uint64
		for row := area.Min.Y; row < area.Max.Y; row++ {
			for column := area.Min.X; column < area.Max.X; column++ {
				r, g, b, a := original.At(column, row).RGBA()
				red, green, blue, alpha = red+uint64(r), green+uint64(g), blue+uint64(b), alpha+uint64(a)
			}
		}
		count := uint64(area.Dx()*area.Dy()) << 8
		drawn.SetRGBA(x, y, color.RGBA{
			R: uint8(red / count), G: uint8(green / count),
			B: uint8(blue / count), A: uint8(alpha / count),
		})
	}
	return drawn
}

func makeTestImages() map[string]image.Image {
	rectangle := image.Rect(3, 5, 44, 32)
	red := image.NewRGBA(rectangle)
	nonPremultiplied := image.NewNRGBA(rectangle)
	red64 := image.NewRGBA64(rectangle)
	nonPremultiplied64 := image.NewNRGBA64(rectangle)
	gray := image.NewGray(rectangle)
	gray16 := image.NewGray16(rectangle)
	ycbcr := image.NewYCbCr(rectangle, image.YCbCrSubsampleRatio420)
	palette := color.Palette{color.NRGBA{R: 0, G: 0, B: 0, A: 0}, color.NRGBA{R: 200, G: 40, B: 90, A: 130}, color.White}
	paletted := image.NewPaletted(rectangle, palette)
	for y := rectangle.Min.Y; y < rectangle.Max.Y; y++ {
		for x := rectangle.Min.X; x < rectangle.Max.X; x++ {
			value := uint8((x*7 + y*13) % 256)
			red.SetRGBA(x, y, color.RGBA{R: value, G: value ^ 0x55, B: value ^ 0xaa, A: 255 - value/3})
			nonPremultiplied.SetNRGBA(x, y, color.NRGBA{R: value, G: value ^ 0x55, B: value ^ 0xaa, A: 255 - value/3})
			red64.SetRGBA64(x, y, color.RGBA64{R: uint16(value) * 257, G: uint16(value^0x55) * 257, B: uint16(value^0xaa) * 257, A: 65535 - uint16(value)*200})
			nonPremultiplied64.SetNRGBA64(x, y, color.NRGBA64{R: uint16(value) * 257, G: uint16(value^0x55) * 257, B: uint16(value^0xaa) * 257, A: 65535 - uint16(value)*200})
			gray.SetGray(x, y, color.Gray{Y: value})
			gray16.SetGray16(x, y, color.Gray16{Y: uint16(value) * 257})
			ycbcr.Y[ycbcr.YOffset(x, y)] = value
			offset := ycbcr.COffset(x, y)
			ycbcr.Cb[offset] = value ^ 0x55
			ycbcr.Cr[offset] = value ^ 0xaa
			paletted.SetColorIndex(x, y, value%3)
		}
	}
	return map[string]image.Image{
		"RGBA": red, "NRGBA": nonPremultiplied, "RGBA64": red64, "NRGBA64": nonPremultiplied64,
		"Gray": gray, "Gray16": gray16, "YCbCr": ycbcr, "Paletted": paletted,
	}
}

func TestRedrawMatchesReferenceForAllTurns(t *testing.T) {
	for name, original := range makeTestImages() {
		for rotation := turn(1); rotation <= 8; rotation++ {
			got := redraw(original, rotation)
			want := referenceRedraw(original, rotation)
			if got.Rect != want.Rect || !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("%s turn %d: redraw does not match the reference", name, rotation)
			}
		}
	}
}

func TestRedrawMatchesReferenceWhenShrinking(t *testing.T) {
	rectangle := image.Rect(0, 0, 2100, 19)
	original := image.NewNRGBA(rectangle)
	for y := range rectangle.Dy() {
		for x := range rectangle.Dx() {
			index := y*original.Stride + x*4
			original.Pix[index] = uint8(x % 256)
			original.Pix[index+1] = uint8(y * 11)
			original.Pix[index+2] = uint8(x/8 + y)
			original.Pix[index+3] = uint8(255 - (x+y)%128)
		}
	}
	for rotation := turn(1); rotation <= 8; rotation++ {
		got := redraw(original, rotation)
		want := referenceRedraw(original, rotation)
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("turn %d: shrinking redraw does not match the reference", rotation)
		}
	}
}
