package read_image

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return "", errors.New("read_image returns a file, not text")
}

func (t Tool) ReadFile(_ context.Context, data jsontext.Value) (mediaType string, content []byte, err error) {
	var arguments struct {
		FilePath string `json:"file_path"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", nil, fmt.Errorf("invalid arguments: %w", err)
	}
	path := arguments.FilePath
	if !filepath.IsAbs(path) {
		path = filepath.Join(t.Directory, path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("%s is not a regular file", path)
	}
	if err := checkIsImage(path); err != nil {
		return "", nil, err
	}
	content, err = os.ReadFile(path)
	if err != nil {
		return "", nil, err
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
