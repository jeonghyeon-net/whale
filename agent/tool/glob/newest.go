package glob

import (
	"bufio"
	"cmp"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

const pathsAtOnce = 512

type foundFile struct {
	path     string
	modified time.Time
}

type newest struct {
	directory string
	maxBytes  int
	reading   sync.Mutex
	listed    *bufio.Reader
	keeping   sync.Mutex
	files     []foundFile
	size      int
}

func (t Tool) newestFirst(listed io.Reader) []byte {
	found := newest{directory: t.Directory, maxBytes: t.MaxOutputBytes, listed: bufio.NewReaderSize(listed, 64<<10)}
	var workers sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		workers.Go(found.work)
	}
	workers.Wait()
	found.trim()
	var text []byte
	for _, file := range found.files {
		text = append(text, file.path...)
	}
	return text
}

func (n *newest) work() {
	for files := n.next(); len(files) > 0; files = n.next() {
		n.keep(n.dated(files))
	}
}

func (n *newest) next() []foundFile {
	n.reading.Lock()
	defer n.reading.Unlock()
	var files []foundFile
	var line string
	var err error
	for err == nil && len(files) < pathsAtOnce {
		line, err = n.listed.ReadString('\n')
		files = append(files, {path: line})
	}
	if err != nil {
		files = files[:len(files)-1]
	}
	return files
}

func (n *newest) dated(files []foundFile) []foundFile {
	for index := range files {
		files[index].modified = n.modified(files[index].path)
	}
	return files
}

func (n *newest) modified(line string) time.Time {
	path := strings.TrimSuffix(line, "\n")
	if !filepath.IsAbs(path) {
		path = n.directory + "/" + path
	}
	info, err := os.Lstat(path)
	if err != nil {
		return {}
	}
	return info.ModTime()
}

func (n *newest) keep(files []foundFile) {
	n.keeping.Lock()
	defer n.keeping.Unlock()
	n.files = append(n.files, files...)
	for _, file := range files {
		n.size += len(file.path)
	}
	if n.size > 4*n.maxBytes {
		n.trim()
	}
}

func (n *newest) trim() {
	slices.SortFunc(n.files, func(a, b foundFile) int {
		return cmp.Or(b.modified.Compare(a.modified), strings.Compare(a.path, b.path))
	})
	kept := 0
	for n.size = 0; kept < len(n.files) && n.size <= n.maxBytes; kept++ {
		n.size += len(n.files[kept].path)
	}
	n.files = slices.Delete(n.files, kept, len(n.files))
}
