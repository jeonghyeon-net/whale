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
	return openLockedFor(ctx, path, maxLockWait)
}

func openLockedFor(ctx context.Context, path string, maxWait time.Duration) (*lockedFile, error) {
	if cause := context.Cause(ctx); cause != nil {
		return nil, cause
	}
	waiting, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()
	for {
		file, err := tryOpenLocked(path)
		if err != errFileBusy {
			if err == nil {
				if cause := context.Cause(ctx); cause != nil {
					file.Close()
					return nil, cause
				}
			}
			return file, err
		}
		if waiting.Err() != nil {
			if cause := context.Cause(ctx); cause != nil {
				return nil, cause
			}
			return nil, err
		}
		timer := time.NewTimer(lockRetryInterval)
		select {
		case <-waiting.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			if cause := context.Cause(ctx); cause != nil {
				return nil, cause
			}
			return nil, err
		case <-timer.C:
		}
	}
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
