package session

import (
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

// Prune with keep zero removes every session family not in use.
func Prune(root, directory string, keep int) (removed []Overview, err error) {
	if keep < 0 {
		return nil, errors.New("keep must not be negative")
	}
	sessions, err := Recent(root, math.MaxInt)
	if directory != "" {
		sessions = slices.DeleteFunc(sessions, func(one Overview) bool { return one.Directory != directory })
	}
	problems := []error{err}
	for _, family := range outdatedFamilies(sessions, keep) {
		problem := family.remove()
		problems = append(problems, problem)
		removed = append(removed, family.unless(problem)...)
	}
	isInUse := func(problem error) bool { return errors.Is(problem, ErrInUse) }
	return removed, errors.Join(slices.DeleteFunc(problems, isInUse)...)
}

type family []Overview

func (f family) unless(problem error) family {
	if problem != nil {
		return nil
	}
	return f
}

func outdatedFamilies(newestFirst []Overview, keep int) []family {
	kept := map[string]bool{}
	for index := 0; index < len(newestFirst) && keep > 0; index++ {
		kept[filepath.Dir(newestFirst[index].Path)] = true
		keep -= newestFirst[index].used()
	}
	isKept := func(one Overview) bool { return kept[filepath.Dir(one.Path)] }
	outdated := map[string]family{}
	for _, one := range slices.DeleteFunc(slices.Clone(newestFirst), isKept) {
		folder := filepath.Dir(one.Path)
		outdated[folder] = append(outdated[folder], one)
	}
	return slices.Collect(maps.Values(outdated))
}

func (o Overview) used() int {
	if o.Name() == "" {
		return 0
	}
	return 1
}

func (f family) remove() error {
	folder := filepath.Dir(f[0].Path)
	files, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	// Recent hides subagents. Lock every log without running log recovery.
	for _, entry := range files {
		if filepath.Ext(entry.Name()) != fileExtension {
			continue
		}
		file, err := os.OpenFile(filepath.Join(folder, entry.Name()), os.O_RDWR, 0)
		if err != nil {
			return err
		}
		defer file.Close()
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return ErrInUse
		}
		if err != nil {
			return err
		}
	}
	// A child may have been created before we acquired the parent's lock.
	now, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	if !slices.EqualFunc(files, now, func(a, b os.DirEntry) bool { return a.Name() == b.Name() }) {
		return ErrInUse
	}
	return os.RemoveAll(folder)
}
