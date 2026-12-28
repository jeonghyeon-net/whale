package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

var errDiskFull = errors.New("it needs more than 1% of the free disk space")

func saveOutput(text string) (path string, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	directory := filepath.Join(cache, "whale", "mcp_output")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	if err := makeRoom(directory, int64(len(text))); err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(text))
	path = filepath.Join(directory, hex.EncodeToString(hash[:])+".txt")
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
		os.Remove(filepath.Join(directory, files[0].Name()))
		used -= files[0].Size()
		files = files[1:]
	}
	return nil
}

func oldestFirst(directory string) (files []fs.FileInfo, used int64) {
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		info, _ := entry.Info()
		files = append(files, info)
	}
	files = slices.DeleteFunc(files, func(file fs.FileInfo) bool { return file == nil })
	for _, file := range files {
		used += file.Size()
	}
	slices.SortFunc(files, func(a, b fs.FileInfo) int { return a.ModTime().Compare(b.ModTime()) })
	return files, used
}
