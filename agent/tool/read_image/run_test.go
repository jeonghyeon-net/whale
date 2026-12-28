package read_image

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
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
	mediaType, content, err := Tool{Directory: directory}.ReadFile(t.Context(), []byte(`{"file_path":"a.png"}`))
	if err != nil || mediaType != "image/png" || !bytes.Equal(content, original) {
		t.Fatal(mediaType, len(content), err)
	}
}

func TestLongImageIsShrunkWithoutChangingItsColor(t *testing.T) {
	white := image.NewGray(image.Rect(0, 0, 150_000, 3))
	for i := range white.Pix {
		white.Pix[i] = 255
	}
	_, content, err := Tool{Directory: writeImage(t, white)}.ReadFile(t.Context(), []byte(`{"file_path":"a.png"}`))
	if err != nil {
		t.Fatal(err)
	}
	shrunk, err := png.Decode(bytes.NewReader(content))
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
	_, _, err := Tool{Directory: directory}.ReadFile(t.Context(), []byte(`{"file_path":"`+path+`"}`))
	if err == nil {
		t.Errorf("%s was accepted", path)
	}
}

func TestLargeWebPIsRefused(t *testing.T) {
	content := []byte("RIFF\x00\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\xb7\x0b\x00\x09\x00\x00")
	if width, height := webPSize(content); width != 3000 || height != 10 {
		t.Fatal(width, height)
	}
	if _, _, err := prepare(content); err == nil {
		t.Fatal("a WebP image of 3000 pixels was accepted")
	}
}
