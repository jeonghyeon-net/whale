package opencode

import (
	"encoding/json/v2"
	"errors"
	"io"
	"os"
)

const settingsExample = `{"accounts":[{"name":"main","api_key":"...","plan":"go"}]}`

type settings struct {
	Accounts          []account `json:"accounts"`
	MaxSilenceSeconds int       `json:"max_silence_seconds,omitzero"`
}

func readSettings(path string) (settings, error) {
	content, err := readPrivateFile(path)
	if err != nil {
		return {}, err
	}
	var read settings
	if err := json.Unmarshal(content, &read, json.RejectUnknownMembers(true)); err != nil {
		return {}, err
	}
	return read, read.check()
}

func readPrivateFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode().IsRegular() && info.Mode().Perm()&^0o600 != 0 {
		err = file.Chmod(0o600)
	}
	if err != nil {
		return nil, err
	}
	return io.ReadAll(file)
}

func (s settings) check() error {
	if len(s.Accounts) == 0 {
		return errors.New(`"accounts" is empty: add at least one account`)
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
