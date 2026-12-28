package ollama

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
)

type settings struct {
	Accounts          []account `json:"accounts"`
	MaxSilenceSeconds int       `json:"max_silence_seconds,omitzero"`
}

func readSettings(path string) (settings, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return {Accounts: {{Name: "local", URL: localURL}}}, nil
	}
	if err != nil {
		return {}, err
	}
	var read settings
	if err := json.Unmarshal(content, &read, json.RejectUnknownMembers(true)); err != nil {
		return {}, err
	}
	for i := range read.Accounts {
		read.Accounts[i].URL = read.Accounts[i].address()
	}
	return read, errors.Join(read.check(), makePrivate(path))
}

func makePrivate(path string) error {
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&^0o600 == 0 {
		return err
	}
	return os.Chmod(path, 0o600)
}

func (s settings) check() error {
	if len(s.Accounts) == 0 {
		return errors.New(`add at least one account, for example {"accounts":[{"name":"main","api_key":"..."}]}`)
	}
	if s.MaxSilenceSeconds < 0 {
		return errors.New(`"max_silence_seconds" is negative: leave it out or make it positive`)
	}
	var problems []error
	for i, one := range s.Accounts {
		problems = append(problems, one.check(), one.checkNameIsNew(s.Accounts[:i]))
	}
	return errors.Join(problems...)
}
