package apply_patch

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"time"
)

const (
	maxLockWait       = 10 * time.Second
	lockRetryInterval = 5 * time.Millisecond
)

var errFileBusy = errors.New("the file is being changed by someone else; try again")

type lockedFile struct {
	*os.File
	info fs.FileInfo
}

func openLocked(ctx context.Context, path string) (*lockedFile, error) {
	waiting, cancel := context.WithTimeout(ctx, maxLockWait)
	defer cancel()
	file, err := tryOpenLocked(path)
	for err == errFileBusy && waiting.Err() == nil {
		time.Sleep(lockRetryInterval)
		file, err = tryOpenLocked(path)
	}
	return file, err
}

func tryOpenLocked(path string) (*lockedFile, error) {
	file, err := os.OpenFile(path, os.O_RDWR|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := lock(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	return {File: file, info: info}, nil
}

func lock(file *os.File) (fs.FileInfo, error) {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == syscall.EWOULDBLOCK || err == syscall.EINTR {
		return nil, errFileBusy
	}
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", file.Name())
	}
	return info, requireUnchanged(file.Name(), info)
}

func requireUnchanged(path string, before fs.FileInfo) error {
	now, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(before, now) || before.Size() != now.Size() || !before.ModTime().Equal(now.ModTime()) {
		return errFileBusy
	}
	return nil
}
