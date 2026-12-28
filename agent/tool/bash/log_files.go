package bash

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	freeSpaceShareOfOne = 100
	freeSpaceShareOfAll = 10
)

func createLogFile() (file *os.File, budget int, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, 0, err
	}
	directory := filepath.Join(cache, "whale", "bash_output")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, 0, err
	}
	free, err := freeSpace(directory)
	if err != nil {
		return nil, 0, err
	}
	removeOldestFiles(directory, free/freeSpaceShareOfAll)
	file, err = os.CreateTemp(directory, time.Now().UTC().Format("20060102T150405.000000000")+"-*.log")
	if err != nil {
		return nil, 0, err
	}
	syscall.Flock(int(file.Fd()), syscall.LOCK_SH)
	return file, free / freeSpaceShareOfOne, nil
}

func freeSpace(directory string) (int, error) {
	var disk syscall.Statfs_t
	err := syscall.Statfs(directory, &disk)
	return int(disk.Bavail) * int(disk.Bsize), err
}

func removeOldestFiles(directory string, budget int) {
	files, _ := os.ReadDir(directory)
	used := 0
	for _, file := range files {
		used += sizeOf(file)
	}
	for index := 0; index < len(files) && used > budget; index++ {
		used -= removeUnusedFile(directory, files[index])
	}
}

func sizeOf(entry fs.DirEntry) int {
	info, err := entry.Info()
	if err != nil {
		return 0
	}
	return int(info.Size())
}

func removeUnusedFile(directory string, entry fs.DirEntry) (freed int) {
	file, err := os.Open(filepath.Join(directory, entry.Name()))
	if err != nil {
		return 0
	}
	defer file.Close()
	if syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == syscall.EWOULDBLOCK {
		return 0
	}
	freed = sizeOf(entry)
	if os.Remove(file.Name()) != nil {
		return 0
	}
	return freed
}
