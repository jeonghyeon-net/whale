package web_fetch

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const freeSpaceShare = 100

var flock = syscall.Flock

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
	if err := flock(int(file.Fd()), syscall.LOCK_SH); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, 0, err
	}
	return file, maxBytes, nil
}

func removeOldestFiles(directory string, maxBytes int64) {
	files, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	oldest := len(files)
	for oldest > 0 {
		fileSize := size(files[oldest-1])
		if fileSize > maxBytes {
			break
		}
		oldest--
		maxBytes -= fileSize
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
	if err := flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		os.Remove(file.Name())
	}
}
