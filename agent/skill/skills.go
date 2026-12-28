package skill

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
)

type Skills struct {
	folders        []string
	maxOutputBytes int
}

func New(home, directory string, maxOutputBytes int) Skills {
	project := projectRoot(directory)
	return {maxOutputBytes: maxOutputBytes, folders: {
		filepath.Join(project, ".whale/skills"),
		filepath.Join(project, ".agents/skills"),
		filepath.Join(project, ".claude/skills"),
		filepath.Join(home, ".whale/skills"),
		filepath.Join(home, ".agents/skills"),
		filepath.Join(home, ".claude/skills"),
	}}
}

func (s Skills) find() (usable, broken []summary) {
	var found []summary
	for _, folder := range s.folders {
		found = append(found, s.readFolder(folder)...)
	}
	usable = slices.DeleteFunc(slices.Clone(found), summary.isBroken)
	broken = slices.DeleteFunc(found, summary.isUsable)
	return firstOfEach(usable, summary.byName), firstOfEach(broken, summary.byFolder)
}

func (s Skills) readFolder(folder string) []summary {
	var found []summary
	entries, err := os.ReadDir(folder)
	if err != nil {
		found = append(found, {folder: folder, problem: err})
	}
	for _, entry := range entries {
		found = append(found, readSummary(filepath.Join(folder, entry.Name()), s.maxOutputBytes))
	}
	return slices.DeleteFunc(found, summary.isAbsent)
}

func firstOfEach(skills []summary, compare func(a, b summary) int) []summary {
	slices.SortStableFunc(skills, compare)
	return slices.CompactFunc(skills, func(a, b summary) bool { return compare(a, b) == 0 })
}

func (s summary) byName(other summary) int   { return cmp.Compare(s.name, other.name) }
func (s summary) byFolder(other summary) int { return cmp.Compare(s.folder, other.folder) }
