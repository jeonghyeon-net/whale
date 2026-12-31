package memory

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

type action string

type arguments struct {
	Action      action     `json:"action"`
	Name        memoryName `json:"name"`
	Description string     `json:"description"`
	Kind        kind       `json:"type"`
	Content     string     `json:"content"`
	Query       string     `json:"query"`
}

func (t Tool) Run(_ context.Context, data jsontext.Value) (string, error) {
	var asked arguments
	if err := json.Unmarshal(data, &asked); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	asked.Name = asked.Name.clean()
	switch asked.Action {
	case "list":
		return t.list("")
	case "search":
		return t.search(strings.TrimSpace(asked.Query))
	case "read":
		return t.read(asked.Name)
	case "save":
		return t.save(asked)
	case "delete":
		return t.delete(asked.Name)
	}
	return "", errors.New("action must be list, read, save, delete, or search")
}

func (t Tool) search(query string) (string, error) {
	if query == "" {
		return "", errors.New("query is required for search")
	}
	return t.list(query)
}

func (t Tool) list(query string) (string, error) {
	names, err := t.names()
	if err != nil {
		return "", err
	}
	var lines []string
	for _, name := range names {
		lines = append(lines, t.describeIfMatching(name, query)...)
	}
	switch {
	case len(lines) > 0:
		return strings.Join(lines, "\n"), nil
	case query != "":
		return "No memory matches " + query + ".", nil
	}
	return "No memories are saved yet.", nil
}

func (t Tool) read(name memoryName) (string, error) {
	if err := name.check(); err != nil {
		return "", err
	}
	text, err := os.ReadFile(t.path(name))
	return string(text), name.explain(err)
}

func (t Tool) save(asked arguments) (string, error) {
	text, err := asked.fileText()
	if err != nil {
		return "", err
	}
	line := fmt.Sprintf("- [%s](%s.md): %s", asked.Name, asked.Name, oneLine(asked.Description))
	err = t.locked(func() error {
		path := t.path(asked.Name)
		previous, readErr := os.ReadFile(path)
		existed := readErr == nil
		if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
			return readErr
		}
		if err := t.write(path, text); err != nil {
			return err
		}
		if err := t.changeIndex(asked.Name, line); err != nil {
			var rollback error
			if existed {
				rollback = t.write(path, string(previous))
			} else if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
				rollback = removeErr
			}
			return errors.Join(err, rollback)
		}
		return nil
	})
	return "Saved " + string(asked.Name) + ".", err
}

func (t Tool) delete(name memoryName) (string, error) {
	if err := name.check(); err != nil {
		return "", err
	}
	err := t.locked(func() error {
		path := t.path(name)
		previous, readErr := os.ReadFile(path)
		if readErr != nil {
			return name.explain(readErr)
		}
		if err := os.Remove(path); err != nil {
			return name.explain(err)
		}
		if err := t.changeIndex(name, ""); err != nil {
			return errors.Join(err, t.write(path, string(previous)))
		}
		return nil
	})
	return "Deleted " + string(name) + ".", err
}

func (t Tool) describeIfMatching(name memoryName, query string) []string {
	text, err := os.ReadFile(t.path(name))
	if err != nil || !strings.Contains(strings.ToLower(string(name)+"\n"+string(text)), strings.ToLower(query)) {
		return nil
	}
	return {describe(name, string(text))}
}
