package session

import (
	"bufio"
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const maxOverviewRecords = 20

type Overview struct {
	Path         string
	Directory    string
	FirstMessage string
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
		found = appendUsed(found, filepath.Join(root, folder.Name(), string(mainFile)))
	}
	slices.SortFunc(found, func(a, b Overview) int { return cmp.Compare(b.LastUsed.UnixNano(), a.LastUsed.UnixNano()) })
	return describeFirst(found, limit), nil
}

func appendUsed(found []Overview, path string) []Overview {
	info, err := os.Stat(path)
	if err != nil {
		return found
	}
	return append(found, Overview{Path: path, LastUsed: info.ModTime()})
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
	file, err := os.Open(o.Path)
	if err != nil {
		return err
	}
	defer file.Close()
	lines := bufio.NewReader(file)
	line, err := lines.ReadBytes('\n')
	for count := 1; err == nil && !o.isCompleteWith(line) && count < maxOverviewRecords; count++ {
		line, err = lines.ReadBytes('\n')
	}
	if o.Directory == "" {
		return errors.New("this is not a readable session log")
	}
	return nil
}

func (o *Overview) isCompleteWith(line []byte) bool {
	read, err := decodeRecord(line)
	if err != nil {
		return false
	}
	if read.Start != nil {
		o.Directory = read.Start.Directory
	}
	if read.User != nil {
		o.FirstMessage = read.User.text()
	}
	return read.User != nil
}
