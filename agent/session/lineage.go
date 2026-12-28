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
}

type lineage []ancestor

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
	if l.index(name) >= 0 {
		return l, "", 0, errors.New("the session log is its own ancestor")
	}
	one, first, err := openAncestor(directory, name, end)
	if err != nil {
		return l, "", 0, err
	}
	parent, until = first.history()
	return append(l, one), parent, until, nil
}

func openAncestor(directory string, name fileName, end int64) (ancestor, start, error) {
	file, err := os.Open(filepath.Join(directory, filepath.Base(string(name))))
	if err != nil {
		return {}, {}, err
	}
	first, err := readStart(file)
	if err != nil {
		file.Close()
		return {}, {}, err
	}
	return {name: name, file: file, end: end}, first, nil
}

func readStart(file *os.File) (start, error) {
	first, err := readRecordAt(file, 0)
	if err != nil || first.Start == nil {
		return {}, errors.Join(fmt.Errorf("%s is not a readable session log", file.Name()), err)
	}
	return *first.Start, nil
}

func (s start) history() (parent fileName, until int64) {
	if s.InheritedUntil == 0 {
		return "", 0
	}
	return s.Parent, s.InheritedUntil
}

func (l lineage) close() {
	for _, one := range l {
		one.file.Close()
	}
}

func (l lineage) index(name fileName) int {
	return slices.IndexFunc(l, func(one ancestor) bool { return one.name == name })
}

func (l lineage) readAt(at position) (record, error) {
	index := l.index(at.File)
	if index < 0 {
		return {}, errors.New("the session log points to an unknown file")
	}
	return readRecordAt(l[index].file, at.Offset)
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
	offset, found, err := lastSummaryBefore(a.file, end)
	if !found || err != nil {
		return nil, err
	}
	read, err := readRecordAt(a.file, offset)
	if err != nil || read.Summary == nil {
		return a.summaryBefore(offset)
	}
	return {summary: *read.Summary, at: {File: a.name, Offset: offset}}, nil
}
