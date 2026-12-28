package read_image

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
)

const (
	longestAcceptedSide = 2000
	mostDecodedPixels   = 1 << 28
)

func prepare(content []byte) (mediaType string, prepared []byte, err error) {
	mediaType = http.DetectContentType(content)
	if mediaType == "image/webp" {
		return mediaType, content, nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err == nil && config.Width*config.Height > mostDecodedPixels {
		return "", nil, fmt.Errorf("the image is too large to open: %d x %d pixels", config.Width, config.Height)
	}
	decoded, format, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return "", nil, fmt.Errorf("this is not a readable PNG, JPEG, WebP or GIF image: %w", err)
	}
	shrunk := shrink(decoded)
	if shrunk == decoded {
		return "image/" + format, content, nil
	}
	return encode(shrunk, format)
}

func encode(shrunk image.Image, format string) (mediaType string, content []byte, err error) {
	var encoded bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&encoded, shrunk, &jpeg.Options{Quality: 90})
		return "image/jpeg", encoded.Bytes(), err
	}
	err = png.Encode(&encoded, shrunk)
	return "image/png", encoded.Bytes(), err
}
