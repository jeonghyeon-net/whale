package write

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	path := t.resolve(arguments.FilePath)
	target, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return create(linkTarget(path), *arguments.Content)
	}
	if err != nil {
		return "", err
	}
	return replace(ctx, target, *arguments.Content)
}

func linkTarget(path string) string {
	link, err := os.Readlink(path)
	if err != nil {
		return path
	}
	if folder, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		path = filepath.Join(folder, filepath.Base(path))
	}
	if filepath.IsAbs(link) {
		return linkTarget(link)
	}
	return linkTarget(filepath.Join(filepath.Dir(path), link))
}

func create(path, content string) (string, error) {
	if err := createFile(path, content); err != nil {
		return "", err
	}
	return "Created " + path, nil
}

func replace(ctx context.Context, path, content string) (string, error) {
	file, err := openLocked(ctx, path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	if err := replaceFile(file, content); err != nil {
		return "", err
	}
	return "Replaced " + path, nil
}
