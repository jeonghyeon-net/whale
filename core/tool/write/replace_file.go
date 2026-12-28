package write

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func replaceFile(original *lockedFile, content string) error {
	temporary, err := newTemporaryFile(original.Name())
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	owner := original.info.Sys().(*syscall.Stat_t)
	temporary.Chown(int(owner.Uid), int(owner.Gid))
	if err := errors.Join(temporary.Chmod(original.info.Mode()), fillAndClose(temporary, content)); err != nil {
		return err
	}
	if err := requireUnchanged(original.Name(), original.info); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), original.Name())
}

func newTemporaryFile(target string) (*os.File, error) {
	name := filepath.Join(filepath.Dir(target), ".whale-"+rand.Text())
	return os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
}

func fillAndClose(file *os.File, content string) error {
	_, err := file.WriteString(content)
	return errors.Join(err, file.Sync(), file.Close())
}
