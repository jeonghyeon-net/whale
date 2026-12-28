package session

import (
	"bufio"
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const maxOverviewRecords = 20

type Overview struct {
	Path         string
	Directory    string
	FirstMessage string
	Title        string
	LastUsed     time.Time
}

func Recent(root string, limit int) ([]Overview, error) {
	folders, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []Overview
	for _, folder := range folders {
		directory := filepath.Join(root, folder.Name())
		entries, err := os.ReadDir(directory)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, fileExtension) {
				continue
			}
			path := filepath.Join(directory, name)
			if name == string(mainFile) || isVisibleFork(path) {
				found = appendUsed(found, path)
			}
		}
	}
	slices.SortFunc(found, func(a, b Overview) int { return cmp.Compare(b.LastUsed.UnixNano(), a.LastUsed.UnixNano()) })
	return describeFirst(found, limit), nil
}

func isVisibleFork(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	first, err := readStart(file)
	return err == nil && first.Kind == "fork"
}

func appendUsed(found []Overview, path string) []Overview {
	info, err := os.Stat(path)
	if err != nil {
		return found
	}
	one := Overview{Path: path, LastUsed: info.ModTime()}
	if titlePath := titleSidecar(path); titlePath != "" {
		if data, err := os.ReadFile(titlePath); err == nil {
			one.Title = normalizeTitle(string(data))
		}
	}
	return append(found, one)
}

func describeFirst(found []Overview, limit int) []Overview {
	var described []Overview
	for len(found) > 0 && len(described) < limit {
		described = appendDescribed(described, found[0])
		found = found[1:]
	}
	return described
}

func appendDescribed(described []Overview, one Overview) []Overview {
	if one.describe() != nil {
		return described
	}
	return append(described, one)
}

func (o *Overview) describe() error {
	seen := map[string]bool{}
	for path := o.Path; path != "" && !seen[path]; {
		seen[path] = true
		parent, err := o.describeFile(path)
		if err != nil {
			return err
		}
		if o.FirstMessage != "" || parent == "" {
			break
		}
		path = filepath.Join(filepath.Dir(path), filepath.Base(string(parent)))
	}
	if o.Directory == "" {
		return errors.New("this is not a readable session log")
	}
	return nil
}

func (o *Overview) describeFile(path string) (parent fileName, err error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	lines := bufio.NewReader(file)
	for count := 0; count < maxOverviewRecords; count++ {
		line, readErr := lines.ReadBytes('\n')
		if len(line) > 0 {
			if read, decodeErr := decodeRecord(line); decodeErr == nil {
				if read.Start != nil && o.Directory == "" {
					o.Directory, parent = read.Start.Directory, read.Start.Parent
				}
				if read.User != nil && o.FirstMessage == "" {
					if text := read.User.text(); !strings.HasPrefix(text, "<system-reminder>") {
						o.FirstMessage = text
						break
					}
				}
			}
		}
		if readErr != nil {
			break
		}
	}
	return parent, nil
}
