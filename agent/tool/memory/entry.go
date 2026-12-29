package memory

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

type memoryName string

type kind string

const (
	indexName   memoryName = "MEMORY"
	unknownKind kind       = "reference"
)

var (
	kinds      = []kind{"user", "feedback", "project", "reference"}
	usableName = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}\p{M} ._-]*$`)
	headerLine = regexp.MustCompile(`(?m)^(description|type):[ \t]*(.*)$`)
)

func (n memoryName) clean() memoryName {
	return memoryName(strings.TrimSuffix(strings.TrimSpace(string(n)), ".md"))
}

func (n memoryName) check() error {
	if !usableName.MatchString(string(n)) || strings.EqualFold(string(n), string(indexName)) {
		return errors.New("name must be a short subject of letters, digits, spaces, dots, - and _")
	}
	return nil
}

func (n memoryName) explain(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("there is no memory %q", n)
	}
	return err
}

func (a arguments) fileText() (string, error) {
	switch {
	case a.Name.check() != nil:
		return "", a.Name.check()
	case oneLine(a.Description) == "":
		return "", errors.New("description is required")
	case !slices.Contains(kinds, a.Kind):
		return "", errors.New("type must be user, feedback, project, or reference")
	case strings.TrimSpace(a.Content) == "":
		return "", errors.New("content is required")
	}
	return fmt.Sprintf("---\nname: %s\ndescription: %s\ntype: %s\n---\n\n%s\n", a.Name, oneLine(a.Description), a.Kind, strings.TrimSpace(a.Content)), nil
}

func describe(name memoryName, text string) string {
	known := map[string]string{}
	header, body, hasHeader := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---")
	if !hasHeader || !strings.HasPrefix(text, "---\n") {
		header, body = "", text
	}
	for _, found := range headerLine.FindAllStringSubmatch(header, -1) {
		known[found[1]] = strings.TrimSpace(found[2])
	}
	firstLine, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	return fmt.Sprintf("- %s [%s]: %s", name, cmp.Or(known["type"], string(unknownKind)), cmp.Or(known["description"], firstLine))
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
