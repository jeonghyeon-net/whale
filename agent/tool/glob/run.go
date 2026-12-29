package glob

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	var arguments struct {
		Pattern string `json:"pattern"`
		Path    string `json:"path"`
	}
	if err := json.Unmarshal(data, &arguments); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	pattern := strings.TrimPrefix(arguments.Pattern, "./")
	if err := checkPattern(pattern); err != nil {
		return "", err
	}
	directory, err := t.folder(arguments.Path)
	if err != nil {
		return "", err
	}
	t.Directory = directory
	options := []string{"--no-config", "--color=never", "--files", "--hidden", "--no-ignore",
		"--glob=" + pattern, "--glob=!.git"}
	if arguments.Path != "" {
		options = append(options, "--", t.Directory)
	}
	found, err := t.search(ctx, options...)
	if found == "" && err == nil {
		return "No files found (symbolic links are not listed)" + hintFor(pattern), nil
	}
	return found, err
}

func checkPattern(pattern string) error {
	if pattern == "" {
		return errors.New("invalid arguments: pattern must be a non-empty string")
	}
	if strings.HasPrefix(pattern, "/") || strings.HasPrefix(pattern, "~/") || strings.HasPrefix(pattern, "../") {
		return errors.New("invalid arguments: pattern is matched below path; give the folder as path and only the rest as pattern")
	}
	return nil
}

func (t Tool) folder(path string) (string, error) {
	folder, err := filepath.EvalSymlinks(t.resolve(path))
	if err != nil {
		return "", err
	}
	info, err := os.Stat(folder)
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("path must be a directory, but %s is a file", folder)
	}
	return folder, err
}

func hintFor(pattern string) string {
	if strings.Contains(pattern, ",") && !strings.Contains(pattern, "{") {
		return "; pattern is one glob, so write *.{ts,js} instead of *.ts,*.js"
	}
	return ""
}
