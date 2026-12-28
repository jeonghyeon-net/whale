package skill

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

type summary struct {
	name        string
	description string
	isHidden    bool
	folder      string
	problem     error
}

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func readSummary(folder string, maxBytes int) summary {
	skill := summary{name: filepath.Base(folder), folder: folder}
	text, _, err := readText(filepath.Join(folder, fileName), maxBytes)
	if err != nil {
		skill.problem = err
		return skill
	}
	header, _, err := splitFrontmatter(text)
	fields := parseFields(header)
	skill.name = cmp.Or(fields["name"], skill.name)
	skill.description = strings.Join(strings.Fields(fields["description"]), " ")
	skill.isHidden = !isFalse(fields["disable-model-invocation"])
	skill.problem = cmp.Or(err, skill.findProblem())
	return skill
}

func (s summary) findProblem() error {
	if !validName.MatchString(s.name) {
		return fmt.Errorf("the name %q may only have letters, digits, - and _", s.name)
	}
	if s.description == "" {
		return errors.New("the frontmatter has no description")
	}
	return nil
}

func (s summary) isUsable() bool { return s.problem == nil }
func (s summary) isBroken() bool { return s.problem != nil }

func (s summary) isAbsent() bool {
	return errors.Is(s.problem, fs.ErrNotExist) || errors.Is(s.problem, syscall.ENOTDIR)
}

func isFalse(value string) bool {
	switch strings.ToLower(value) {
	case "", "false", "no", "off", "0":
		return true
	}
	return false
}
