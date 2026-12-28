package openai

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const lockRetryInterval = 20 * time.Millisecond

type settingsLock struct{ file *os.File }

func (f settingsFile) lock(ctx context.Context) (settingsLock, error) {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return {}, err
	}
	file, err := os.OpenFile(f.path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return {}, err
	}
	if err := waitForLock(ctx, file); err != nil {
		file.Close()
		return {}, fmt.Errorf("%s: %w", file.Name(), err)
	}
	return {file: file}, nil
}

func waitForLock(ctx context.Context, file *os.File) error {
	err := tryLock(file)
	for isBusy(err) && ctx.Err() == nil {
		time.Sleep(lockRetryInterval)
		err = tryLock(file)
	}
	if isBusy(err) {
		return fmt.Errorf("another whale keeps it locked: %w", ctx.Err())
	}
	return err
}

func tryLock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func isBusy(err error) bool {
	return errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EINTR)
}

func (l settingsLock) release() {
	syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	l.file.Close()
}
