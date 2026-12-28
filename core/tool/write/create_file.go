package write

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func createFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		return err
	}
	temporary, err := newTemporaryFile(path)
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if err := fillAndClose(temporary, content); err != nil {
		return err
	}
	err = os.Link(temporary.Name(), path)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return err
	}
	return os.Rename(temporary.Name(), path)
}
