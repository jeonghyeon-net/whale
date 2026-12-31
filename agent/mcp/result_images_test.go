package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

// webPData returns a valid-looking WebP header padded to exactly size bytes,
// which read_image.Prepare accepts and returns unchanged.
func webPData(size int) []byte {
	if size < 30 {
		panic("webPData needs at least 30 bytes")
	}
	data := make([]byte, size)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(size-8))
	copy(data[8:], "WEBP")
	copy(data[12:], "VP8X")
	return data
}

func TestImageLimitsAcceptExactModuloThreeSizes(t *testing.T) {
	t.Parallel()
	for _, size := range []int{30, 31, 32} {
		data := base64.StdEncoding.EncodeToString(webPData(size))
		if got := decodedSize(data); got != int64(size) {
			t.Fatalf("decodedSize(%d bytes) = %d, want %d", size, got, size)
		}
		withBreaks := data[:4] + "\n" + data[4:]
		if got := decodedSize(withBreaks); got != int64(size) {
			t.Fatalf("decodedSize(%d bytes with newline) = %d, want %d", size, got, size)
		}

		part := contentPart{Type: "image", Data: data}
		var total int64
		part.prepareImage(imageLimits{maxImageBytes: size, maxImages: 1, maxTotalBytes: int64(size)}, &total)
		if part.pictureProblem != nil {
			t.Fatalf("size %d was rejected at its exact per-image limit: %v", size, part.pictureProblem)
		}
		if total != int64(size) {
			t.Fatalf("size %d counted as %d bytes", size, total)
		}

		part = contentPart{Type: "image", Data: withBreaks}
		total = 0
		part.prepareImage(imageLimits{maxImageBytes: size, maxImages: 1, maxTotalBytes: int64(size)}, &total)
		if part.pictureProblem != nil {
			t.Fatalf("size %d with newline was rejected at its exact limit: %v", size, part.pictureProblem)
		}
		if total != int64(size) {
			t.Fatalf("size %d with newline counted as %d bytes", size, total)
		}

		tooBig := base64.StdEncoding.EncodeToString(webPData(size + 1))
		part = contentPart{Type: "image", Data: tooBig}
		total = 0
		part.prepareImage(imageLimits{maxImageBytes: size, maxImages: 1, maxTotalBytes: int64(size + 1)}, &total)
		if part.pictureProblem == nil || !strings.Contains(part.pictureProblem.Error(), "too large") {
			t.Fatalf("size %d was accepted over the %d byte limit: %v", size+1, size, part.pictureProblem)
		}
		if total != 0 {
			t.Fatalf("rejected image counted as %d bytes", total)
		}
	}
}

func TestTotalImageLimitUsesDecodedSizes(t *testing.T) {
	t.Parallel()
	for _, size := range []int{30, 31} {
		data := base64.StdEncoding.EncodeToString(webPData(size))
		limits := imageLimits{maxImageBytes: size + 2, maxImages: 2, maxTotalBytes: int64(2 * size)}
		var total int64
		for i := 0; i < 2; i++ {
			part := contentPart{Type: "image", Data: data}
			part.prepareImage(limits, &total)
			if part.pictureProblem != nil {
				t.Fatalf("size %d image %d was rejected at the exact total limit: %v", size, i, part.pictureProblem)
			}
		}
		if total != int64(2*size) {
			t.Fatalf("two %d byte images counted as %d bytes", size, total)
		}
		over := contentPart{Type: "image", Data: base64.StdEncoding.EncodeToString(webPData(size + 2))}
		over.prepareImage(limits, &total)
		if over.pictureProblem == nil || !strings.Contains(over.pictureProblem.Error(), "too large") {
			t.Fatalf("image over the exact total limit was accepted: %v", over.pictureProblem)
		}
		if total != int64(2*size) {
			t.Fatalf("rejected image changed total to %d bytes", total)
		}
	}
}

func TestDefaultImageLimitsAcceptExactBoundaries(t *testing.T) {
	perImage := base64.StdEncoding.EncodeToString(webPData(defaultMaxImageBytes))
	part := contentPart{Type: "image", Data: perImage}
	var total int64
	part.prepareImage(defaultImageLimits, &total)
	if part.pictureProblem != nil {
		t.Fatalf("exact %d byte image was rejected by default limits: %v", defaultMaxImageBytes, part.pictureProblem)
	}
	if total != defaultMaxImageBytes {
		t.Fatalf("exact %d byte image counted as %d bytes", defaultMaxImageBytes, total)
	}

	// Five images of different modulo-3 sizes sum to exactly the 32 MiB total limit.
	q := 6_710_886
	sizes := []int{q - 1, q + 1, q + 1, q, q + 1}
	sum := 0
	for _, size := range sizes {
		sum += size
	}
	if sum != defaultMaxTotalImageBytes {
		t.Fatalf("test sizes sum to %d, want %d", sum, defaultMaxTotalImageBytes)
	}
	limits := imageLimits{maxImageBytes: defaultMaxImageBytes, maxImages: 10, maxTotalBytes: defaultMaxTotalImageBytes}
	total = 0
	for i, size := range sizes {
		part := contentPart{Type: "image", Data: base64.StdEncoding.EncodeToString(webPData(size))}
		part.prepareImage(limits, &total)
		if part.pictureProblem != nil {
			t.Fatalf("image %d (%d bytes) was rejected before the exact total limit: %v", i, size, part.pictureProblem)
		}
	}
	if total != defaultMaxTotalImageBytes {
		t.Fatalf("exact total counted as %d bytes, want %d", total, defaultMaxTotalImageBytes)
	}

	over := contentPart{Type: "image", Data: base64.StdEncoding.EncodeToString(webPData(30))}
	over.prepareImage(limits, &total)
	if over.pictureProblem == nil || !strings.Contains(over.pictureProblem.Error(), "too large") {
		t.Fatalf("image over the exact 32 MiB total was accepted: %v", over.pictureProblem)
	}
	if total != defaultMaxTotalImageBytes {
		t.Fatalf("rejected image changed total to %d bytes", total)
	}
}

func TestFailedImageDoesNotAttachOrUseTotalBudget(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	valid := encoded.Bytes()
	damaged := []byte("RIFF\xff\xff\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x01\x00\x00")
	result := callResult{Content: []contentPart{
		{Type: "image", Data: base64.StdEncoding.EncodeToString(damaged)},
		{Type: "image", Data: base64.StdEncoding.EncodeToString(valid)},
	}}
	result.prepareImagesWithLimits(imageLimits{
		maxImageBytes: max(len(damaged), len(valid)),
		maxImages:     10,
		maxTotalBytes: int64(len(valid)),
	})
	if result.Content[0].pictureProblem == nil {
		t.Fatal("damaged WebP was accepted")
	}
	if got := result.Content[0].picture; got.MediaType != "" || got.Content != nil {
		t.Fatalf("failed image retained picture: %+v", got)
	}
	if problem := result.Content[1].pictureProblem; problem != nil {
		t.Fatalf("valid image was rejected after a failed image: %v", problem)
	}
	var kept [][]byte
	for mediaType, content := range result.images() {
		if mediaType != "image/png" {
			t.Fatalf("kept unexpected image %q", mediaType)
		}
		kept = append(kept, content)
	}
	if len(kept) != 1 || !bytes.Equal(kept[0], valid) {
		t.Fatalf("kept %d images, want only the valid PNG", len(kept))
	}
}

func TestImagesExcludeFailedPictures(t *testing.T) {
	result := callResult{Content: []contentPart{
		{Type: "image", picture: read_image.Picture{MediaType: "image/png", Content: []byte("failed")}, pictureProblem: errors.New("failed")},
		{Type: "image", picture: read_image.Picture{MediaType: "image/png", Content: []byte("kept")}},
	}}
	var kept []string
	for mediaType, content := range result.images() {
		kept = append(kept, mediaType+":"+string(content))
	}
	if len(kept) != 1 || kept[0] != "image/png:kept" {
		t.Fatalf("kept %v, want only the valid picture", kept)
	}
}
