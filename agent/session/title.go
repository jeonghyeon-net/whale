package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxTitleLetters = 80

func (s *Session) Title() string { return readTitle(s.Path()) }

func (s *Session) SetTitle(text string) error {
	title, err := normalizeTitle(text)
	if err != nil {
		return err
	}
	path := titlePath(s.Path())
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	if _, err := temp.WriteString(title); err != nil {
		temp.Close()
		return errors.Join(err, removeIfExists(tempPath))
	}
	if err := temp.Close(); err != nil {
		return errors.Join(err, removeIfExists(tempPath))
	}
	if err := os.Rename(tempPath, path); err != nil {
		return errors.Join(err, removeIfExists(tempPath))
	}
	return nil
}

func normalizeTitle(text string) (string, error) {
	title := oneLine(text)
	if title == "" {
		return "", errors.New("the title is empty")
	}
	if utf8.RuneCountInString(title) > maxTitleLetters {
		return "", fmt.Errorf("the title is longer than %d characters", maxTitleLetters)
	}
	return title, nil
}

func readTitle(logPath string) string {
	title, _ := os.ReadFile(titlePath(logPath))
	return oneLine(string(title))
}

func titlePath(logPath string) string {
	return strings.TrimSuffix(logPath, fileExtension) + ".title"
}

func oneLine(text string) string {
	isGap := func(letter rune) bool { return unicode.IsSpace(letter) || unicode.IsControl(letter) }
	return strings.Join(strings.FieldsFunc(text, isGap), " ")
}

func (s *Session) GoalPath() string {
	if s.name == mainFile {
		return filepath.Join(s.folder, "goal.json")
	}
	return strings.TrimSuffix(s.Path(), fileExtension) + ".goal.json"
}

func ID(logPath string) string {
	if filepath.Base(logPath) == string(mainFile) {
		return filepath.Base(filepath.Dir(logPath))
	}
	return strings.TrimSuffix(filepath.Base(logPath), fileExtension)
}
