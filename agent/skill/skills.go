package skill

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
)

type Skills struct {
	folders        []string
	forProject     string
	forAll         string
	maxOutputBytes int
	cache          *skillCache
}

type skillCache struct {
	mutex   sync.Mutex
	folders map[string]*skillFolderCache
}

type skillFolderCache struct {
	stamp  fileStamp
	names  []string
	skills map[string]cachedSkill
}

type fileStamp struct {
	size    int64
	mode    fs.FileMode
	modTime int64
}

type cachedSkill struct {
	stamp   fileStamp
	summary summary
}

func New(home, directory string, maxOutputBytes int) Skills {
	project := projectRoot(directory)
	forProject, forAll := filepath.Join(project, ".whale/skills"), filepath.Join(home, ".whale/skills")
	return {maxOutputBytes: maxOutputBytes, forProject: forProject, forAll: forAll, cache: &skillCache{}, folders: {
		forProject,
		filepath.Join(project, ".agents/skills"),
		forAll,
		filepath.Join(home, ".agents/skills"),
	}}
}

func (s Skills) find() (usable, broken []summary) {
	var found []summary
	if s.cache == nil {
		for _, folder := range s.folders {
			found = append(found, s.readFolder(folder)...)
		}
	} else {
		s.cache.mutex.Lock()
		for _, folder := range s.folders {
			found = append(found, s.readFolderCached(folder)...)
		}
		s.cache.mutex.Unlock()
	}
	usable = slices.DeleteFunc(slices.Clone(found), summary.isBroken)
	broken = slices.DeleteFunc(found, summary.isUsable)
	return firstOfEach(usable, summary.byName), firstOfEach(broken, summary.byFolder)
}

func stampOf(info fs.FileInfo) fileStamp {
	return fileStamp{size: info.Size(), mode: info.Mode(), modTime: info.ModTime().UnixNano()}
}

func (s Skills) readFolderCached(folder string) []summary {
	info, err := os.Stat(folder)
	if err != nil {
		return s.readFolder(folder)
	}
	if s.cache.folders == nil {
		s.cache.folders = map[string]*skillFolderCache{}
	}
	folderStamp := stampOf(info)
	cached := s.cache.folders[folder]
	if cached == nil || cached.stamp != folderStamp {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return s.readFolder(folder)
		}
		names := make([]string, len(entries))
		for index, entry := range entries {
			names[index] = entry.Name()
		}
		cached = &skillFolderCache{stamp: folderStamp, names: names, skills: map[string]cachedSkill{}}
		s.cache.folders[folder] = cached
	}
	var found []summary
	for _, name := range cached.names {
		path := filepath.Join(folder, name)
		fileInfo, err := os.Stat(filepath.Join(path, fileName))
		if err != nil {
			delete(cached.skills, path)
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				found = append(found, summary{name: name, folder: path, problem: err})
			} else {
				found = append(found, readSummary(path, s.maxOutputBytes))
			}
			continue
		}
		stamp := stampOf(fileInfo)
		if previous, ok := cached.skills[path]; ok && previous.stamp == stamp {
			found = append(found, previous.summary)
			continue
		}
		current := readSummary(path, s.maxOutputBytes)
		if current.problem == nil {
			cached.skills[path] = cachedSkill{stamp: stamp, summary: current}
		} else {
			// Retry failed reads so a transient open or read error does not
			// stick until the file stamp changes.
			delete(cached.skills, path)
		}
		found = append(found, current)
	}
	return slices.DeleteFunc(found, summary.isAbsent)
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
