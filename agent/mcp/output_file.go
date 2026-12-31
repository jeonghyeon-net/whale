package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
)

var errDiskFull = errors.New("it needs more than 1% of the free disk space")

var outputMutex sync.Mutex

func saveOutput(text string) (path string, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	directory := filepath.Join(cache, "whale", "mcp_output")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	outputMutex.Lock()
	defer outputMutex.Unlock()
	hasher := sha256.New()
	if _, err := io.WriteString(hasher, text); err != nil {
		return "", err
	}
	path = filepath.Join(directory, hex.EncodeToString(hasher.Sum(nil))+".txt")
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return path, nil
	}
	if err := makeRoom(directory, int64(len(text))); err != nil {
		return "", err
	}
	return path, writeWhole(path, text)
}

func writeWhole(path, text string) error {
	file, err := os.CreateTemp(filepath.Dir(path), "unfinished-*")
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	err = errors.Join(err, file.Close())
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}

func makeRoom(directory string, needed int64) error {
	var disk syscall.Statfs_t
	if err := syscall.Statfs(directory, &disk); err != nil {
		return err
	}
	budget := int64(disk.Bavail)*int64(disk.Bsize)/100 - needed
	if budget < 0 {
		return errDiskFull
	}
	files, used := oldestFirst(directory)
	for used > budget {
		if len(files) == 0 {
			return errDiskFull
		}
		file := files[0]
		if err := os.Remove(filepath.Join(directory, file.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		used -= file.Size()
		files = files[1:]
	}
	return nil
}

func oldestFirst(directory string) (files []fs.FileInfo, used int64) {
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		files = append(files, info)
	}
	for _, file := range files {
		used += file.Size()
	}
	slices.SortFunc(files, func(a, b fs.FileInfo) int { return a.ModTime().Compare(b.ModTime()) })
	return files, used
}
