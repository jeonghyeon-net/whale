package session

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	maxOverviewMessages = 20
	reminderStart       = "<system-reminder>"
)

type Overview struct {
	Path         string
	Directory    string
	FirstMessage string
	Title        string
	LastUsed     time.Time
}

func (o Overview) Name() string { return cmp.Or(o.Title, oneLine(o.FirstMessage)) }

func Recent(root string, limit int) ([]Overview, error) {
	found, err := RecentCandidates(root)
	if err != nil {
		return nil, err
	}
	return describeFirst(found, limit), nil
}

// RecentCandidates returns session candidates ordered by most recent use
// without reading their transcripts, titles, or first user messages.
// Call Describe on a candidate to fill those fields.
func RecentCandidates(root string) ([]Overview, error) {
	folders, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []Overview
	for _, folder := range folders {
		found = appendUsed(found, filepath.Join(root, folder.Name()))
	}
	slices.SortFunc(found, func(a, b Overview) int { return cmp.Compare(b.LastUsed.UnixNano(), a.LastUsed.UnixNano()) })
	return found, nil
}

func appendUsed(found []Overview, folder string) []Overview {
	files, _ := os.ReadDir(folder)
	for _, file := range files {
		path := filepath.Join(folder, file.Name())
		isMain := file.Name() == string(mainFile)
		if !isMain && filepath.Ext(path) != fileExtension {
			continue
		}
		first, err := readStartFile(path)
		if err != nil {
			continue
		}
		if !isMain && first.Kind != userFork {
			continue
		}
		found = append(found, {Path: path, Directory: first.Directory, LastUsed: usedAt(file)})
	}
	return found
}

func usedAt(file fs.DirEntry) time.Time {
	info, err := file.Info()
	if err != nil {
		return {}
	}
	return info.ModTime()
}

func readStartFile(path string) (start, error) {
	file, err := os.Open(path)
	if err != nil {
		return start{}, err
	}
	defer file.Close()
	return readStart(file)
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

func (o *Overview) Describe() error {
	files, err := openLineage(filepath.Dir(o.Path), fileName(filepath.Base(o.Path)), 1<<62)
	if err != nil {
		return err
	}
	defer files.close()
	first, err := readStart(files[len(files)-1].file)
	o.Directory, o.Title = first.Directory, readTitle(o.Path)
	o.FirstMessage = files.firstUserText()
	return err
}

func (o *Overview) describe() error { return o.Describe() }

func (l lineage) firstUserText() string {
	var last Said
	seen := 0
	l.transcript(func(said Said, _ error) bool {
		last, seen = said, seen+1
		return said.Speaker != User && seen < maxOverviewMessages
	})
	if last.Speaker != User {
		return ""
	}
	return last.Text
}

func isReminder(text string) bool { return strings.HasPrefix(text, reminderStart) }
