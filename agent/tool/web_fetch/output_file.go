package web_fetch

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const freeSpaceShare = 100

func createOutputFile() (file *os.File, maxBytes int, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, 0, err
	}
	directory := filepath.Join(cache, "whale", "web_fetch_output")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, 0, err
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs(directory, &disk); err != nil {
		return nil, 0, err
	}
	maxBytes = int(uint64(disk.Bavail) * uint64(disk.Bsize) / freeSpaceShare)
	removeOldestFiles(directory, int64(maxBytes))
	file, err = os.CreateTemp(directory, time.Now().UTC().Format("20060102T150405.000000000")+"-*.md")
	if err != nil {
		return nil, 0, err
	}
	syscall.Flock(int(file.Fd()), syscall.LOCK_SH)
	return file, maxBytes, nil
}

func removeOldestFiles(directory string, maxBytes int64) {
	files, _ := os.ReadDir(directory)
	oldest := len(files)
	for oldest > 0 && size(files[oldest-1]) <= maxBytes {
		oldest--
		maxBytes -= size(files[oldest])
	}
	for _, file := range files[:oldest] {
		removeUnusedFile(directory, file)
	}
}

func size(file fs.DirEntry) int64 {
	info, err := file.Info()
	if err != nil {
		return 0
	}
	return info.Size()
}

func removeUnusedFile(directory string, entry fs.DirEntry) {
	file, err := os.Open(filepath.Join(directory, entry.Name()))
	if err != nil {
		return
	}
	defer file.Close()
	if syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != syscall.EWOULDBLOCK {
		os.Remove(file.Name())
	}
}
