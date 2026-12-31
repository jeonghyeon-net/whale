package read_image

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"os"
	"strings"
	"syscall"
)

const mostFileBytes = 64 << 20

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return "", errors.New("read_image returns a file, not text")
}

func (t Tool) RunWithFiles(ctx context.Context, data jsontext.Value) (text string, files iter.Seq2[string, []byte], err error) {
	var arguments struct {
		FilePath string `json:"file_path"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if arguments.FilePath == "" {
		return "", nil, errors.New("file_path is required")
	}
	path := t.resolve(arguments.FilePath)
	picture, err := readPictureContext(ctx, path)
	if err != nil {
		return "", nil, err
	}
	return picture.describe(path), func(yield func(string, []byte) bool) { yield(picture.MediaType, picture.Content) }, nil
}

func readPicture(path string) (Picture, error) {
	return readPictureContext(context.Background(), path)
}

func readPictureContext(ctx context.Context, path string) (Picture, error) {
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return {}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return {}, err
	}
	if !info.Mode().IsRegular() {
		return {}, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > mostFileBytes {
		return {}, fmt.Errorf("%s is too large to open: %d bytes (at most %d)", path, info.Size(), mostFileBytes)
	}
	content := make([]byte, 0, min(info.Size(), mostFileBytes))
	buffer := make([]byte, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return {}, err
		}
		length, readErr := file.Read(buffer)
		if length > 0 {
			if len(content)+length > mostFileBytes {
				return {}, fmt.Errorf("%s is too large to open (at most %d bytes)", path, mostFileBytes)
			}
			content = append(content, buffer[:length]...)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return {}, readErr
		}
	}
	if kind := http.DetectContentType(content); !strings.HasPrefix(kind, "image/") {
		return {}, fmt.Errorf("%s is not an image but %s", path, kind)
	}
	picture, err := prepareContext(ctx, content)
	if err != nil {
		return {}, err
	}
	if err := ctx.Err(); err != nil {
		return {}, err
	}
	return picture, nil
}
