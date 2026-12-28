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
)

const maxImageBytes = 64 << 20

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return "", errors.New("read_image returns a file, not text")
}

func (t Tool) RunWithFiles(_ context.Context, data jsontext.Value) (text string, files iter.Seq2[string, []byte], err error) {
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
	picture, err := readPicture(path)
	if err != nil {
		return "", nil, err
	}
	return picture.describe(path), func(yield func(string, []byte) bool) { yield(picture.MediaType, picture.Content) }, nil
}

func readPicture(path string) (Picture, error) {
	info, err := os.Stat(path)
	if err != nil {
		return {}, err
	}
	if !info.Mode().IsRegular() {
		return {}, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > maxImageBytes {
		return {}, fmt.Errorf("%s is too large to open (%d bytes; the limit is %d)", path, info.Size(), maxImageBytes)
	}
	if err := checkIsImage(path); err != nil {
		return {}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return {}, err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		return {}, err
	}
	if len(content) > maxImageBytes {
		return {}, fmt.Errorf("%s is too large to open (the limit is %d bytes)", path, maxImageBytes)
	}
	return Prepare(content)
}

func checkIsImage(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	beginning := make([]byte, 512)
	length, _ := io.ReadFull(file, beginning)
	if kind := http.DetectContentType(beginning[:length]); !strings.HasPrefix(kind, "image/") {
		return fmt.Errorf("%s is not an image but %s", path, kind)
	}
	return nil
}
