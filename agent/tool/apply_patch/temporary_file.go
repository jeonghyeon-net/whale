package apply_patch

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

type temporaryFile struct {
	*os.File
	path    string
	hasName bool
}

func newTemporaryFile(path string) (*temporaryFile, error) {
	unnamed, err := os.OpenFile(filepath.Dir(path), os.O_WRONLY|openUnnamed, 0o666)
	if err == nil {
		return {File: unnamed, path: path}, nil
	}
	named, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	return {File: named, path: path, hasName: true}, err
}

func (t *temporaryFile) imitate(info fs.FileInfo) error {
	if info == nil {
		return nil
	}
	owner := info.Sys().(*syscall.Stat_t)
	return errors.Join(t.Chown(int(owner.Uid), int(owner.Gid)), t.Chmod(info.Mode()))
}

func (t *temporaryFile) fill(content string) error {
	_, err := t.WriteString(content)
	return errors.Join(err, t.Sync())
}

func (t *temporaryFile) moveTo(target string) error {
	if err := t.giveName(); err != nil {
		return err
	}
	err := os.Rename(t.path, target)
	t.hasName = err != nil
	return err
}

func (t *temporaryFile) giveName() error {
	if t.hasName {
		return nil
	}
	err := linkUnnamed(t.File, t.path)
	t.hasName = err == nil
	return err
}

func (t *temporaryFile) discard() {
	t.Close()
	if t.hasName {
		os.Remove(t.path)
	}
}
