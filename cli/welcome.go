package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/jeonghyeon-net/whale/agent"
)

//go:embed assets/whale-chan.png
var whaleChanImage []byte

var welcomeOnce sync.Once

func (f *feed) welcome(route agent.Route, directory string) {
	_ = route
	_ = directory
	welcomeOnce.Do(showWelcomeImage)
}

func showWelcomeImage() {
	if !isTerminal(os.Stdout) {
		return
	}
	path, err := cacheWelcomeImage()
	if err != nil {
		return
	}
	_, _ = openImageViewer(path)
}

func cacheWelcomeImage() (string, error) {
	folder, err := os.UserCacheDir()
	if err != nil {
		folder = os.TempDir()
	}
	folder = filepath.Join(folder, "whale")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(folder, "whale-chan.png")
	if current, err := os.ReadFile(path); err == nil && string(current) == string(whaleChanImage) {
		return path, nil
	}
	file, err := os.CreateTemp(folder, ".welcome-*")
	if err != nil {
		return "", err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err := file.Write(whaleChanImage); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(name, path); err != nil {
		return "", fmt.Errorf("cache welcome image: %w", err)
	}
	return path, nil
}
