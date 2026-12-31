package mcp

import (
	"encoding/base64"
	"fmt"
	"iter"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

const (
	defaultMaxImageBytes      = 8 << 20
	defaultMaxImages          = 20
	defaultMaxTotalImageBytes = 32 << 20
)

type imageLimits struct {
	maxImageBytes int
	maxImages     int
	maxTotalBytes int64
}

var defaultImageLimits = imageLimits{
	maxImageBytes: defaultMaxImageBytes,
	maxImages:     defaultMaxImages,
	maxTotalBytes: defaultMaxTotalImageBytes,
}

func (r callResult) prepareImages() {
	r.prepareImagesWithLimits(defaultImageLimits)
}

func (r callResult) prepareImagesWithLimits(limits imageLimits) {
	var total int64
	seen := 0
	for index := range r.Content {
		part := &r.Content[index]
		if part.Type != "image" {
			continue
		}
		seen++
		if limits.maxImages > 0 && seen > limits.maxImages {
			part.pictureProblem = fmt.Errorf("the tool result has too many images (at most %d)", limits.maxImages)
			continue
		}
		part.prepareImage(limits, &total)
	}
}

func (p *contentPart) prepareImage(limits imageLimits, total *int64) {
	p.picture, p.pictureProblem = read_image.Picture{}, nil
	estimated := decodedSize(p.Data)
	if limits.maxImageBytes > 0 && estimated > int64(limits.maxImageBytes) {
		p.pictureProblem = fmt.Errorf("the image is too large to attach: about %d bytes is over the %d byte limit", estimated, limits.maxImageBytes)
		return
	}
	if limits.maxTotalBytes > 0 && *total+estimated > limits.maxTotalBytes {
		p.pictureProblem = fmt.Errorf("the tool result's images are too large to attach: over %d bytes in total", limits.maxTotalBytes)
		return
	}
	data, err := base64.StdEncoding.DecodeString(p.Data)
	if err != nil {
		p.pictureProblem = err
		return
	}
	if limits.maxImageBytes > 0 && len(data) > limits.maxImageBytes {
		p.pictureProblem = fmt.Errorf("the image is too large to attach: %d bytes is over the %d byte limit", len(data), limits.maxImageBytes)
		return
	}
	if limits.maxTotalBytes > 0 && *total+int64(len(data)) > limits.maxTotalBytes {
		p.pictureProblem = fmt.Errorf("the tool result's images are too large to attach: over %d bytes in total", limits.maxTotalBytes)
		return
	}
	picture, err := read_image.Prepare(data)
	if err != nil {
		p.pictureProblem = err
		return
	}
	*total += int64(len(data))
	p.picture = picture
}

// decodedSize returns the exact decoded byte count of standard padded base64,
// ignoring the CR and LF bytes that StdEncoding.DecodeString skips. It avoids
// base64.StdEncoding.DecodedLen's padding overestimate of up to two bytes.
func decodedSize(encoded string) int64 {
	symbols := 0
	for i := 0; i < len(encoded); i++ {
		switch encoded[i] {
		case '\r', '\n', '=':
			continue
		default:
			symbols++
		}
	}
	size := symbols / 4 * 3
	switch symbols % 4 {
	case 2:
		size++
	case 3:
		size += 2
	}
	return int64(size)
}

func (r callResult) images() iter.Seq2[string, []byte] {
	images := slices.DeleteFunc(slices.Clone(r.Content), func(part contentPart) bool {
		return part.pictureProblem != nil || part.picture.Content == nil
	})
	return func(yield func(string, []byte) bool) {
		for index := 0; index < len(images) && yield(images[index].picture.MediaType, images[index].picture.Content); index++ {
		}
	}
}

func (p contentPart) describeImage() string {
	if p.pictureProblem != nil {
		return "[image unavailable: " + p.pictureProblem.Error() + "]"
	}
	return fmt.Sprintf("[image: %s, %d x %d pixels]", p.picture.MediaType, p.picture.ShownSize.X, p.picture.ShownSize.Y)
}
