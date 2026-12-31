package read_image

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
)

const (
	longestAcceptedSide = 2000
	mostDecodedPixels   = 1 << 25
)

type Picture struct {
	MediaType string
	Content   []byte
	Size      image.Point
	ShownSize image.Point
}

func Prepare(content []byte) (Picture, error) {
	return PrepareContext(context.Background(), content)
}

func PrepareContext(ctx context.Context, content []byte) (Picture, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return prepareContext(ctx, content)
}

func prepareContext(ctx context.Context, content []byte) (Picture, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	if http.DetectContentType(content) == webP {
		size, err := checkWebP(content)
		if err != nil {
			return Picture{}, err
		}
		return Picture{MediaType: webP, Content: content, Size: size, ShownSize: size}, nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err == nil {
		width, height := uint64(config.Width), uint64(config.Height)
		if width > 0 && height > 0 && width > uint64(mostDecodedPixels)/height {
			return {}, fmt.Errorf("the image is too large to open: %d x %d pixels", config.Width, config.Height)
		}
	}
	decoded, format, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return {}, fmt.Errorf("this is not a readable PNG, JPEG, WebP or GIF image: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	turn := readTurn(content)
	size := turn.size(decoded.Bounds().Size())
	if turn == upright && fitted(size) == size {
		return {MediaType: "image/" + format, Content: content, Size: size, ShownSize: size}, nil
	}
	drawn := redraw(decoded, turn)
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	mediaType, encoded, err := encode(drawn, format)
	if err != nil {
		return Picture{}, err
	}
	return Picture{MediaType: mediaType, Content: encoded, Size: size, ShownSize: drawn.Rect.Max}, nil
}

func (p Picture) describe(path string) string {
	text := fmt.Sprintf("Read %s (%s, %d x %d pixels", path, p.MediaType, p.Size.X, p.Size.Y)
	if p.ShownSize != p.Size {
		text += fmt.Sprintf(", shown at %d x %d", p.ShownSize.X, p.ShownSize.Y)
	}
	return text + ")"
}

func encode(drawn *image.RGBA, format string) (mediaType string, content []byte, err error) {
	var encoded bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&encoded, drawn, &jpeg.Options{Quality: 90})
		return "image/jpeg", encoded.Bytes(), err
	}
	err = png.Encode(&encoded, drawn)
	return "image/png", encoded.Bytes(), err
}
