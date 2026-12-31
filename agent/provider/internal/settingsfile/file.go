package settingsfile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	lockRetryInterval = 20 * time.Millisecond
)

// Resolve returns the symlink target of path, or path itself when it does not
// exist yet.
func Resolve(path string) string {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		return target
	}
	return path
}

// Lock takes an exclusive process-wide lock for the file at path.
func Lock(path string) (unlock func(), err error) {
	return LockContext(context.Background(), path)
}

// LockContext takes an exclusive process-wide lock for the file at path,
// giving up when ctx ends.
func LockContext(ctx context.Context, path string) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			file.Close()
			return nil, fmt.Errorf("%s: %w", file.Name(), err)
		}
		if ctx.Err() != nil {
			file.Close()
			return nil, fmt.Errorf("another whale keeps it locked: %w", ctx.Err())
		}
		time.Sleep(lockRetryInterval)
	}
	return func() {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}

// Replace atomically replaces path with content and syncs the directory so the
// rename survives a crash.
func Replace(path string, content []byte) error {
	path = Resolve(path)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".new-*")
	if err != nil {
		return err
	}
	name := file.Name()
	_, err = file.Write(content)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
		return err
	}
	return SyncDir(dir)
}

// SyncDir flushes directory entries after a rename.
func SyncDir(path string) error {
	folder, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(folder.Sync(), folder.Close())
}
