package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type ancestor struct {
	name fileName
	file *os.File
	end  int64
	size int64
}

type lineage []ancestor

const (
	unboundedEnd    = int64(1 << 62)
	maxSummaryScan  = 1024
	maxSummaryChain = 1024
)

func openLineage(directory string, name fileName, end int64) (lineage, error) {
	var opened lineage
	var err error
	for err == nil && name != "" {
		opened, name, end, err = opened.withAncestor(directory, name, end)
	}
	if err != nil {
		opened.close()
		return nil, err
	}
	slices.Reverse(opened)
	return opened, nil
}

func (l lineage) withAncestor(directory string, name fileName, end int64) (longer lineage, parent fileName, until int64, err error) {
	name = fileName(filepath.Base(string(name)))
	if l.index(name) >= 0 {
		return l, "", 0, errors.New("the session log is its own ancestor")
	}
	one, first, err := openAncestor(directory, name, end)
	if err != nil {
		return l, "", 0, err
	}
	parent, until, err = first.history()
	if err != nil {
		one.file.Close()
		return l, "", 0, err
	}
	return append(l, one), parent, until, nil
}

func openAncestor(directory string, name fileName, end int64) (ancestor, start, error) {
	if end < 0 {
		return {}, {}, errors.New("the session log ends before it starts")
	}
	file, err := os.Open(filepath.Join(directory, filepath.Base(string(name))))
	if err != nil {
		return {}, {}, err
	}
	first, err := readStart(file)
	if err != nil {
		file.Close()
		return {}, {}, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return {}, {}, err
	}
	size := info.Size()
	if end == unboundedEnd {
		end = size
	} else if end > size {
		file.Close()
		return {}, {}, fmt.Errorf("%s: the inherited history ends past the file", file.Name())
	} else if !atRecordBoundary(file, size, end) {
		file.Close()
		return {}, {}, fmt.Errorf("%s: the inherited history ends in the middle of a record", file.Name())
	}
	return {name: name, file: file, end: end, size: size}, first, nil
}

func readStart(file *os.File) (start, error) {
	first, err := readRecordAt(file, 0)
	if err != nil || first.Start == nil {
		return {}, errors.Join(fmt.Errorf("%s is not a readable session log", file.Name()), err)
	}
	return *first.Start, nil
}

func (s start) history() (parent fileName, until int64, err error) {
	if s.InheritedUntil == 0 {
		return "", 0, nil
	}
	if s.InheritedUntil < 0 {
		return "", 0, errors.New("the inherited history ends before it starts")
	}
	if s.Parent == "" {
		return "", 0, errors.New("the inherited history has no parent")
	}
	return s.Parent, s.InheritedUntil, nil
}

func (l lineage) close() {
	for _, one := range l {
		one.file.Close()
	}
}

func (l lineage) index(name fileName) int {
	return slices.IndexFunc(l, func(one ancestor) bool { return one.name == name })
}

func (l lineage) validPosition(at position) bool {
	if at == (position{}) {
		return true
	}
	if at.File == "" || at.Offset < 0 {
		return false
	}
	index := l.index(at.File)
	if index < 0 || at.Offset > l[index].end {
		return false
	}
	return atRecordBoundary(l[index].file, l[index].size, at.Offset)
}

func (l lineage) readAt(at position) (record, error) {
	if at.Offset < 0 {
		return {}, errors.New("the session log points to a negative position")
	}
	index := l.index(at.File)
	if index < 0 {
		return {}, errors.New("the session log points to an unknown file")
	}
	if at.Offset >= l[index].end {
		return {}, errors.New("the session log points past the end of a file")
	}
	if !atRecordBoundary(l[index].file, l[index].size, at.Offset) {
		return {}, errors.New("the session log points into the middle of a record")
	}
	return readRecordAt(l[index].file, at.Offset)
}

func atRecordBoundary(file *os.File, size, offset int64) bool {
	if offset < 0 || offset > size {
		return false
	}
	if offset == 0 || offset == size {
		return true
	}
	var previous [1]byte
	n, err := file.ReadAt(previous[:], offset-1)
	return n == 1 && err == nil && previous[0] == '\n'
}

func (l lineage) latestSummary() (*placedSummary, error) {
	var found *placedSummary
	var err error
	for index := len(l) - 1; index >= 0 && found == nil && err == nil; index-- {
		found, err = l[index].summaryBefore(l[index].end)
	}
	return found, err
}

func (a ancestor) summaryBefore(end int64) (*placedSummary, error) {
	for range maxSummaryScan {
		if end <= 0 {
			return nil, nil
		}
		offset, found, err := lastSummaryBefore(a.file, end)
		if !found || err != nil {
			return nil, err
		}
		read, err := readRecordAt(a.file, offset)
		if err == nil && read.Summary != nil {
			return &placedSummary{summary: *read.Summary, at: {File: a.name, Offset: offset}}, nil
		}
		if offset >= end {
			return nil, nil
		}
		end = offset
	}
	return nil, errors.New("too many damaged summary records")
}
