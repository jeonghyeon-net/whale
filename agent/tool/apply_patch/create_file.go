package apply_patch

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func createFile(path, content string, like fs.FileInfo) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o777); err != nil {
		return err
	}
	temporary, err := newTemporaryFile(filepath.Join(directory, ".whale-"+rand.Text()))
	if err != nil {
		return err
	}
	defer temporary.discard()
	if err := temporary.imitate(like); err != nil {
		return err
	}
	if err := temporary.fill(content); err != nil {
		return err
	}
	if !temporary.hasName {
		return linkUnnamed(temporary.File, path)
	}
	err = os.Link(temporary.path, path)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return err
	}
	return temporary.moveTo(path)
}
