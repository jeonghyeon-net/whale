package bash

import (
	"os"
	"path/filepath"
	"time"
)

const maxOutputFiles = 200

func createOutputFile() (*os.File, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(cache, "whale", "bash_output")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}
	removeOldestFiles(directory)
	return os.CreateTemp(directory, time.Now().UTC().Format("20060102T150405.000000000")+"-*.log")
}

func removeOldestFiles(directory string) {
	files, _ := os.ReadDir(directory)
	for len(files) >= maxOutputFiles {
		os.Remove(filepath.Join(directory, files[0].Name()))
		files = files[1:]
	}
}
