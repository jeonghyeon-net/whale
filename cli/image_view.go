package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

var errNoImageViewer = errors.New("no image viewer available")

// openImageViewer opens the original file in a native image viewer so the
// user sees the real image instead of a low-resolution terminal approximation.
func openImageViewer(path string) (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return startImageViewer("open", "Preview", path)
	case "linux":
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return "", errNoImageViewer
		}
		return startImageViewer("xdg-open", "image viewer", path)
	default:
		return "", errNoImageViewer
	}
}

func startImageViewer(command, name, path string) (string, error) {
	binary, err := exec.LookPath(command)
	if err != nil {
		return "", err
	}
	process := exec.Command(binary, path)
	if err := process.Start(); err != nil {
		return "", err
	}
	go process.Wait()
	return name, nil
}
