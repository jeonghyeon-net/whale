package apply_patch

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"unicode/utf8"
)

type change struct {
	*operation
	path     string
	target   string
	original *lockedFile
	edited   string
}

func (t Tool) prepare(ctx context.Context, operation *operation) (*change, error) {
	prepared := &change{operation: operation, path: t.resolve(operation.path)}
	if operation.action == add {
		return prepared, requireMissing(prepared.path)
	}
	info, err := os.Lstat(prepared.path)
	if err != nil {
		return prepared, err
	}
	isLink := info.Mode()&fs.ModeSymlink != 0
	if operation.action == remove {
		return prepared, requireFile(prepared.path, isLink || info.Mode().IsRegular())
	}
	if operation.moveTo != "" {
		prepared.target = t.resolve(operation.moveTo)
		err = errors.Join(requireMissing(prepared.target), requireFile(prepared.path, !isLink))
	}
	if err != nil || prepared.isOnlyMoved() {
		return prepared, err
	}
	return prepared, prepared.open(ctx)
}

func (c *change) isOnlyMoved() bool { return c.target != "" && len(c.hunks) == 0 }

func requireMissing(path string) error {
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func requireFile(path string, isFile bool) error {
	if isFile {
		return nil
	}
	return fmt.Errorf("%s is not a regular file", path)
}

func (c *change) open(ctx context.Context) error {
	path, err := filepath.EvalSymlinks(c.path)
	if err != nil {
		return err
	}
	c.original, err = openLocked(ctx, path)
	if err != nil {
		return err
	}
	content, err := readContent(c.original)
	if err != nil {
		return err
	}
	c.edited, err = c.edit(content)
	if err == nil && c.edited == content && c.target == "" {
		return fmt.Errorf("the update of %s changes nothing", c.operation.path)
	}
	if err == nil && !utf8.ValidString(content) && slices.ContainsFunc(c.hunks, (*hunk).addsLetters) {
		return errNotUTF8
	}
	return err
}

func (c *change) close() {
	if c.original != nil {
		c.original.Close()
	}
}

func (c *change) apply() error {
	switch c.action {
	case add:
		return createFile(c.path, c.content.String(), nil)
	case remove:
		return os.Remove(c.path)
	}
	if c.isOnlyMoved() {
		return move(c.path, c.target)
	}
	if c.target == "" {
		return replaceFile(c.original, c.edited)
	}
	if err := requireUnchanged(c.original.Name(), c.original.info); err != nil {
		return err
	}
	if err := createFile(c.target, c.edited, c.original.info); err != nil {
		return err
	}
	if err := os.Remove(c.path); err != nil {
		removeErr := fmt.Errorf("%s could not be removed after writing %s: %w", c.path, c.target, err)
		if cleanupErr := os.Remove(c.target); cleanupErr != nil {
			removeErr = errors.Join(removeErr, fmt.Errorf("%s could not be removed: %w", c.target, cleanupErr))
		}
		return removeErr
	}
	return nil
}

func move(path, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o777); err != nil {
		return err
	}
	if err := requireMissing(target); err != nil {
		return err
	}
	err := os.Rename(path, target)
	if errors.Is(err, syscall.EXDEV) {
		return fmt.Errorf("%s is on another file system; nothing was moved, use mv in bash", target)
	}
	return err
}

func (c *change) describe() string {
	switch {
	case c.action == add:
		return "A " + c.path
	case c.action == remove:
		return "D " + c.path
	case c.target != "":
		return "M " + c.path + " -> " + c.target
	}
	return "M " + c.path
}
