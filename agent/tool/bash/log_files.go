package bash

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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
	temporary, err := os.CreateTemp(directory, ".tmp-")
	if err != nil {
		return nil, 0, err
	}
	if err := syscall.Flock(int(temporary.Fd()), syscall.LOCK_SH); err != nil {
		temporary.Close()
		os.Remove(temporary.Name())
		return nil, 0, err
	}
	final := filepath.Join(directory, time.Now().UTC().Format("20060102T150405.000000000")+"-"+strings.TrimPrefix(filepath.Base(temporary.Name()), ".tmp-")+".log")
	if err := os.Rename(temporary.Name(), final); err != nil {
		temporary.Close()
		os.Remove(temporary.Name())
		return nil, 0, err
	}
	file, err = os.OpenFile(final, os.O_RDWR, 0)
	if err != nil {
		temporary.Close()
		os.Remove(final)
		return nil, 0, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH); err != nil {
		file.Close()
		temporary.Close()
		os.Remove(final)
		return nil, 0, err
	}
	temporary.Close()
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
		if !isLogFile(file) {
			continue
		}
		used += sizeOf(file)
	}
	for index := 0; index < len(files) && used > budget; index++ {
		if !isLogFile(files[index]) {
			continue
		}
		used -= removeUnusedFile(directory, files[index])
	}
}

func isLogFile(entry fs.DirEntry) bool {
	return !entry.IsDir() && strings.HasSuffix(entry.Name(), ".log")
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
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return 0
	}
	freed = sizeOf(entry)
	if os.Remove(file.Name()) != nil {
		return 0
	}
	return freed
}
