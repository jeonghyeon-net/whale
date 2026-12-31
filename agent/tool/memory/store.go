package memory

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

func (t Tool) folder() string { return filepath.Join(t.Home, ".whale", "memory") }

func (t Tool) path(name memoryName) string { return filepath.Join(t.folder(), string(name)+".md") }

func (t Tool) names() ([]memoryName, error) {
	files, err := os.ReadDir(t.folder())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var names []memoryName
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".md") {
			continue
		}
		info, infoErr := file.Info()
		if infoErr != nil || !info.Mode().IsRegular() {
			continue
		}
		names = append(names, memoryName(strings.TrimSuffix(file.Name(), ".md")))
	}
	isOther := func(name memoryName) bool { return name.check() != nil }
	return slices.DeleteFunc(names, isOther), err
}

func (t Tool) changeIndex(name memoryName, line string) error {
	index, err := os.ReadFile(t.path(indexName))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	lines := slices.DeleteFunc(strings.Split(string(index), "\n"), func(line string) bool { return line == "" })
	at := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, "- ["+string(name)+"]("+string(name)+".md)") })
	switch {
	case at >= 0 && line == "":
		lines = slices.Delete(lines, at, at+1)
	case at >= 0:
		lines[at] = line
	case line != "":
		lines = append(lines, line)
	}
	return t.write(t.path(indexName), strings.Join(lines, "\n")+"\n")
}

func (t Tool) locked(change func() error) error {
	if err := os.MkdirAll(t.folder(), 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(t.folder(), ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return change()
}

func (t Tool) write(path, text string) error {
	file, err := os.CreateTemp(t.folder(), ".new-*")
	if err != nil {
		return err
	}
	name := file.Name()
	remove := true
	defer func() {
		if remove {
			_ = os.Remove(name)
		}
	}()
	_, err = file.WriteString(text)
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	remove = false
	return nil
}
