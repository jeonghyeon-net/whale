package apply_patch

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func replaceFile(original *lockedFile, content string) error {
	path := replacementPath(original.Name())
	os.Remove(path)
	temporary, err := newTemporaryFile(path)
	if err != nil {
		return err
	}
	defer temporary.discard()
	owner := original.info.Sys().(*syscall.Stat_t)
	temporary.Chown(int(owner.Uid), int(owner.Gid))
	if err := temporary.Chmod(original.info.Mode()); err != nil {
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
