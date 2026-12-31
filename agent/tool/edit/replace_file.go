package edit

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

func replaceFile(original *lockedFile, content string) error {
	path := replacementPath(original.Name())
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove stale replacement %s: %w", path, err)
	}
	temporary, err := newTemporaryFile(path)
	if err != nil {
		return err
	}
	defer temporary.discard()
	owner := original.info.Sys().(*syscall.Stat_t)
	if err := errors.Join(temporary.Chown(int(owner.Uid), int(owner.Gid)), temporary.Chmod(original.info.Mode())); err != nil {
		return err
	}
	if err := temporary.fill(content); err != nil {
		return err
	}
	if err := requireUnchanged(original.Name(), original.info); err != nil {
		return err
	}
	return temporary.moveTo(original.Name())
}

func replacementPath(target string) string {
	directory, name := filepath.Split(target)
	hash := sha256.Sum256([]byte(name))
	return filepath.Join(directory, fmt.Sprintf(".whale-%x", hash[:8]))
}
