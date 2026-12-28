package main

import (
	"bufio"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type historyLine struct {
	Directory string `json:"directory"`
	Text      string `json:"text"`
}

func historyPath(home string) string { return filepath.Join(home, ".whale", "history.jsonl") }

func readHistory(home, directory string) ([]string, error) {
	file, err := os.Open(historyPath(home))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var texts []string
	reader := bufio.NewReader(file)
	for err == nil {
		var line []byte
		line, err = reader.ReadBytes('\n')
		texts = append(texts, textFrom(directory, line)...)
	}
	return texts, nil
}

func textFrom(directory string, line []byte) []string {
	var read historyLine
	if json.Unmarshal(line, &read) != nil || read.Directory != directory {
		return nil
	}
	return []string{read.Text}
}

func saveHistory(home, directory, text string) error {
	line, err := json.Marshal(historyLine{directory, text})
	if err != nil {
		return err
	}
	path := historyPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}

func (c *chat) searchHistory() {
	newestFirst, isKnown := slices.Clone(c.editor.history), map[string]bool{}
	slices.Reverse(newestFirst)
	newestFirst = slices.DeleteFunc(newestFirst, func(text string) bool {
		wasKnown := isKnown[text]
		isKnown[text] = true
		return wasKnown
	})
	if len(newestFirst) > 0 {
		c.pick(choosing(tr("picker_search_prompts"), newestFirst, c.editor.set))
	}
}
