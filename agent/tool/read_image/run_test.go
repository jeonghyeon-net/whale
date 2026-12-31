package read_image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeImage(t *testing.T, picture image.Image) (directory string) {
	directory = t.TempDir()
	var encoded bytes.Buffer
	err := png.Encode(&encoded, picture)
	if err := errors.Join(err, os.WriteFile(filepath.Join(directory, "a.png"), encoded.Bytes(), 0o600)); err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestSmallImageStaysAsItIs(t *testing.T) {
	directory := writeImage(t, image.NewRGBA(image.Rect(0, 0, 30, 20)))
	original, _ := os.ReadFile(filepath.Join(directory, "a.png"))
	picture, err := readPicture(filepath.Join(directory, "a.png"))
	if err != nil || picture.MediaType != "image/png" || !bytes.Equal(picture.Content, original) {
		t.Fatal(picture.MediaType, len(picture.Content), err)
	}
}

func TestLongImageIsShrunkWithoutChangingItsColor(t *testing.T) {
	white := image.NewGray(image.Rect(0, 0, 150_000, 3))
	for i := range white.Pix {
		white.Pix[i] = 255
	}
	picture, err := readPicture(filepath.Join(writeImage(t, white), "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	shrunk, err := png.Decode(bytes.NewReader(picture.Content))
	if err != nil || shrunk.Bounds().Dx() != 2000 {
		t.Fatal(shrunk.Bounds(), err)
	}
	if red, _, _, _ := shrunk.At(5, 0).RGBA(); red != 0xffff {
		t.Fatalf("white became %x", red)
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	directory := t.TempDir()
	os.WriteFile(filepath.Join(directory, "a.txt"), []byte("hello"), 0o600)
	for _, path := range []string{"a.txt", ".", "missing.png"} {
		requireRefused(t, directory, path)
	}
}

func requireRefused(t *testing.T, directory, path string) {
	_, _, err := Tool{Directory: directory}.RunWithFiles(t.Context(), []byte(`{"file_path":"`+path+`"}`))
	if err == nil {
		t.Errorf("%s was accepted", path)
	}
}

func TestLargeWebPIsRefused(t *testing.T) {
	content := []byte("RIFF\x00\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\xb7\x0b\x00\x09\x00\x00")
	if width, height := webPSize(content); width != 3000 || height != 10 {
		t.Fatal(width, height)
	}
	if _, err := Prepare(content); err == nil {
		t.Fatal("a WebP image of 3000 pixels was accepted")
	}
}

func TestPhotosAreTurnedUpright(t *testing.T) {
	stored := image.NewRGBA(image.Rect(0, 0, 40, 20))
	draw.Draw(stored, image.Rect(0, 0, 40, 10), image.NewUniform(color.White), image.Point{}, draw.Src)
	var encoded bytes.Buffer
	jpeg.Encode(&encoded, stored, nil)
	exif := "\xff\xe1\x00\x22Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00"
	photo := slices.Concat(encoded.Bytes()[:2], []byte(exif), encoded.Bytes()[2:])
	picture, err := Prepare(photo)
	if err != nil || picture.ShownSize != image.Pt(20, 40) {
		t.Fatal(picture.ShownSize, err)
	}
	turned, _ := jpeg.Decode(bytes.NewReader(picture.Content))
	left, _, _, _ := turned.At(2, 20).RGBA()
	right, _, _, _ := turned.At(17, 20).RGBA()
	if left > 0x2000 || right < 0xe000 {
		t.Fatalf("left %x, right %x", left, right)
	}
}

func TestShrunkImagesKeepAsMuchAsAllowed(t *testing.T) {
	picture, err := readPicture(filepath.Join(writeImage(t, image.NewRGBA(image.Rect(0, 0, 2500, 1000))), "a.png"))
	if err != nil || picture.describe("a.png") != "Read a.png (image/png, 2500 x 1000 pixels, shown at 2000 x 800)" {
		t.Fatal(picture.describe("a.png"), err)
	}
	config, _ := png.DecodeConfig(bytes.NewReader(picture.Content))
	if config.ColorModel == color.RGBA64Model || config.ColorModel == color.NRGBA64Model {
		t.Fatal("the image has 16 bits a color")
	}
}

func TestDamagedWebPIsRefused(t *testing.T) {
	for _, content := range []string{"RIFF\x00\x00\x00\x00WEBPVP8 ", "RIFF\xff\xff\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x01\x00\x00"} {
		wantDamaged(t, content)
	}
}

func wantDamaged(t *testing.T, content string) {
	t.Helper()
	picture, err := Prepare([]byte(content))
	if err == nil {
		t.Errorf("%q was accepted", content)
	}
	if picture.MediaType != "" || picture.Content != nil || picture.Size != (image.Point{}) || picture.ShownSize != (image.Point{}) {
		t.Errorf("%q returned a picture with an error: %+v", content, picture)
	}
}
