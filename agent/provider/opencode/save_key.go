package opencode

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/loop"
	"github.com/jeonghyeon-net/whale/agent/provider/internal/settingsfile"
)

func SaveKey(path string, name loop.AccountName, key string) error {
	path = settingsfile.Resolve(path)
	unlock, err := settingsfile.Lock(path)
	if err != nil {
		return err
	}
	defer unlock()
	saved, err := readSettings(path)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	saved.put({Name: name, APIKey: apiKey(key)})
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
}

func replaceFile(path string, content []byte) error {
	return settingsfile.Replace(path, content)
}
