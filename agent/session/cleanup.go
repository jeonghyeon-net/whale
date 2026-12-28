package session

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Delete removes a stored session log and its sidecar files. It refuses to
// delete a session that is currently open (locked) by another process.
func Delete(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	locked := false
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return ErrInUse
		}
		return err
	}
	locked = true
	defer func() {
		if locked {
			_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		}
		_ = file.Close()
	}()
	children, _ := childSubagentLogs(path)
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var problems []error
	for _, sidecar := range sessionSidecars(path) {
		if err := os.Remove(sidecar); err != nil && !errors.Is(err, fs.ErrNotExist) {
			problems = append(problems, err)
		}
	}
	for _, child := range children {
		if err := Delete(child); err != nil && !errors.Is(err, fs.ErrNotExist) {
			problems = append(problems, err)
		}
	}
	_ = os.Remove(filepath.Dir(path))
	return errors.Join(problems...)
}

// childSubagentLogs returns hidden subagent logs whose parent is path. Visible
// fork logs are independent sessions and are never included.
func childSubagentLogs(path string) ([]string, error) {
	folder := filepath.Dir(path)
	base := filepath.Base(path)
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var children []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, string(fileExtension)) || name == base {
			continue
		}
		file, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			continue
		}
		start, startErr := readStart(file)
		file.Close()
		if startErr == nil && start.Kind == "subagent" && filepath.Base(string(start.Parent)) == base {
			children = append(children, filepath.Join(folder, name))
		}
	}
	return children, nil
}

func sessionSidecars(path string) []string {
	title := titleSidecar(path)
	if !strings.HasSuffix(path, string(fileExtension)) {
		return []string{title}
	}
	base := strings.TrimSuffix(path, string(fileExtension))
	goal := base + ".goal.json"
	if filepath.Base(path) == string(mainFile) {
		goal = filepath.Join(filepath.Dir(path), "goal.json")
	}
	return []string{title, goal}
}

// Prune keeps the newest keep visible sessions and deletes the rest. When
// directory is empty the limit is global across every directory; otherwise
// only that directory is considered. Sessions that are currently open are
// skipped.
func Prune(root, directory string, keep int) ([]Overview, error) {
	if keep < 1 {
		return nil, errors.New("keep must be at least 1")
	}
	all, err := Recent(root, math.MaxInt)
	if err != nil {
		return nil, err
	}
	kept := 0
	var removed []Overview
	var problems []error
	for _, one := range all {
		if directory != "" && one.Directory != directory {
			continue
		}
		if kept < keep {
			kept++
			continue
		}
		if err := Delete(one.Path); err != nil {
			if errors.Is(err, ErrInUse) {
				continue
			}
			problems = append(problems, fmt.Errorf("%s: %w", SessionID(one.Path), err))
			continue
		}
		removed = append(removed, one)
	}
	return removed, errors.Join(problems...)
}
