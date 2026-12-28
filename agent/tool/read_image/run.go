package read_image

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	content, err = os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	return prepare(content)
}
