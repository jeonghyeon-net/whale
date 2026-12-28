package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxTitleRunes = 80

func normalizeTitle(raw string) string {
	var cleaned strings.Builder
	for _, letter := range raw {
		switch {
		case unicode.IsControl(letter):
			cleaned.WriteRune(' ')
		default:
			cleaned.WriteRune(letter)
		}
	}
	return strings.Join(strings.Fields(cleaned.String()), " ")
}

func (s *Session) titlePath() string {
	return filepath.Join(s.folder, strings.TrimSuffix(string(s.name), fileExtension)+".title")
}

func (s *Session) Title() string {
	data, err := os.ReadFile(s.titlePath())
	if err != nil {
		return ""
	}
	return normalizeTitle(string(data))
}

func (s *Session) SetTitle(raw string) error {
	title := normalizeTitle(raw)
	if title == "" {
		return errors.New("session title is empty")
	}
	if utf8.RuneCountInString(title) > MaxTitleRunes {
		return errors.New("session title is too long")
	}
	path := s.titlePath()
	file, err := os.CreateTemp(s.folder, ".title-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.WriteString(title + "\n"); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func titleSidecar(path string) string {
	if !strings.HasSuffix(path, string(fileExtension)) {
		return ""
	}
	return strings.TrimSuffix(path, string(fileExtension)) + ".title"
}
