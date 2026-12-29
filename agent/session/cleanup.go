package session

import (
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
)

func Prune(root, directory string, keep int) (removed []Overview, err error) {
	if keep < 1 {
		return nil, errors.New("keep must be at least 1")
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

func (f family) remove() (err error) {
	var opened []*log
	for index := 0; err == nil && index < len(f); index++ {
		opened, err = appendOpened(opened, f[index].Path)
	}
	if err == nil {
		err = os.RemoveAll(filepath.Dir(f[0].Path))
	}
	for _, one := range opened {
		one.close()
	}
	return err
}

func appendOpened(opened []*log, path string) ([]*log, error) {
	one, err := openLog(path, os.O_RDWR)
	if err != nil {
		return opened, err
	}
	return append(opened, one), nil
}
