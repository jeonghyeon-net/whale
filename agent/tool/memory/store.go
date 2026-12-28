package memory

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

type entry struct {
	name        string
	description string
	kind        string
	content     string
}

func (t Tool) folder() string { return filepath.Join(t.Home, ".whale", "memory") }

func (t Tool) prepare() error {
	return os.MkdirAll(t.folder(), 0o700)
}

func memoryName(raw string) (string, error) {
	name := strings.TrimSuffix(strings.TrimSpace(raw), ".md")
	if name == "" || len(name) > 80 || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) {
		return "", errors.New("name must be a short file name without slashes or a leading dot")
	}
	for _, letter := range name {
		if letter < ' ' || letter == 0x7f {
			return "", errors.New("name must not contain control characters")
		}
	}
	return name, nil
}

func (t Tool) memoryPath(raw string) (string, string, error) {
	name, err := memoryName(raw)
	if err != nil {
		return "", "", err
	}
	return filepath.Join(t.folder(), name+".md"), name, nil
}

func parseEntry(name, text string) entry {
	found := entry{name: name, kind: "reference"}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.HasPrefix(text, "---\n") {
		if end := strings.Index(text[4:], "\n---"); end >= 0 {
			header := text[4 : 4+end]
			rest := text[4+end+4:]
			if strings.HasPrefix(rest, "\n") {
				rest = rest[1:]
			}
			for line := range strings.SplitSeq(header, "\n") {
				key, value, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				value = strings.TrimSpace(value)
				switch strings.TrimSpace(strings.ToLower(key)) {
				case "name":
					if value != "" {
						found.name = value
					}
				case "description":
					found.description = value
				case "type":
					if value != "" {
						found.kind = value
					}
				}
			}
			found.content = strings.TrimSpace(rest)
			return found
		}
	}
	found.content = strings.TrimSpace(text)
	first, rest, _ := strings.Cut(found.content, "\n")
	found.description = strings.TrimSpace(first)
	found.content = strings.TrimSpace(rest)
	return found
}

func (t Tool) readEntry(raw string) (entry, error) {
	path, _, err := t.memoryPath(raw)
	if err != nil {
		return entry{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return entry{}, fmt.Errorf("memory %q does not exist", strings.TrimSuffix(strings.TrimSpace(raw), ".md"))
		}
		return entry{}, err
	}
	name := strings.TrimSuffix(filepath.Base(path), ".md")
	return parseEntry(name, string(data)), nil
}

func (t Tool) entries() ([]entry, error) {
	items, err := os.ReadDir(t.folder())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []entry
	for _, item := range items {
		name := item.Name()
		if item.IsDir() || name == "MEMORY.md" || !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, ".") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(t.folder(), name))
		if err != nil {
			continue
		}
		found = append(found, parseEntry(strings.TrimSuffix(name, ".md"), string(data)))
	}
	slices.SortFunc(found, func(a, b entry) int { return strings.Compare(a.name, b.name) })
	return found, nil
}

func cleanLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func formatEntry(found entry) string {
	description := found.description
	if description == "" {
		description = "(no description)"
	}
	return fmt.Sprintf("name: %s\ntype: %s\ndescription: %s\n\n%s", found.name, found.kind, description, found.content)
}

func (t Tool) saveEntry(input entry) error {
	path, name, err := t.memoryPath(input.name)
	if err != nil {
		return err
	}
	input.name = name
	input.description = cleanLine(input.description)
	input.content = strings.TrimSpace(strings.ReplaceAll(input.content, "\r\n", "\n"))
	if input.description == "" {
		return errors.New("description is required")
	}
	if input.content == "" {
		return errors.New("content is required")
	}
	switch input.kind {
	case "user", "feedback", "project", "reference":
	default:
		return errors.New("type must be user, feedback, project, or reference")
	}
	var body strings.Builder
	fmt.Fprintf(&body, "---\nname: %s\ndescription: %s\ntype: %s\n---\n\n%s\n", input.name, input.description, input.kind, input.content)
	return t.withLock(func() error {
		if err := writeAtomic(path, []byte(body.String())); err != nil {
			return err
		}
		return t.updateIndexLocked(func(lines []string) []string {
			line := fmt.Sprintf("- [%s](%s.md): %s", input.name, input.name, input.description)
			for i, existing := range lines {
				if strings.Contains(existing, "]("+input.name+".md)") {
					lines[i] = line
					return lines
				}
			}
			return append(lines, line)
		})
	})
}

func (t Tool) deleteEntry(raw string) error {
	path, name, err := t.memoryPath(raw)
	if err != nil {
		return err
	}
	return t.withLock(func() error {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return t.updateIndexLocked(func(lines []string) []string {
			return slices.DeleteFunc(lines, func(line string) bool { return strings.Contains(line, "]("+name+".md)") })
		})
	})
}

func (t Tool) withLock(change func() error) error {
	if err := t.prepare(); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(t.folder(), ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	return change()
}

func (t Tool) updateIndexLocked(edit func([]string) []string) error {
	indexPath := filepath.Join(t.folder(), "MEMORY.md")
	data, err := os.ReadFile(indexPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var lines []string
	for line := range strings.SplitSeq(strings.TrimRight(string(data), "\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	lines = edit(lines)
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\n") + "\n"
	}
	return writeAtomic(indexPath, []byte(content))
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	name := file.Name()
	ok := false
	defer func() {
		if !ok {
			os.Remove(name)
		}
	}()
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
}
