package ollama

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func SaveKey(path string, name loop.AccountName, key string) error {
	saved, err := readSettings(path)
	saved.put({Name: name, APIKey: apiKey(key), URL: cloudURL})
	if err := errors.Join(err, saved.check()); err != nil {
		return err
	}
	content, err := json.Marshal(saved, jsontext.Multiline(true))
	if err != nil {
		return err
	}
	return replaceFile(path, content)
}

func (s *settings) put(added account) {
	index := slices.IndexFunc(s.Accounts, func(one account) bool { return one.Name == added.Name })
	if index < 0 {
		s.Accounts = append(s.Accounts, added)
		return
	}
	s.Accounts[index].APIKey = added.APIKey
	s.Accounts[index].URL = cmp.Or(s.Accounts[index].URL, added.URL)
}

func replaceFile(path string, content []byte) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	err = errors.Join(err, file.Sync(), file.Close())
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}
