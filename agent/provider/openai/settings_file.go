package openai

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type settingsFile struct{ path string }

func (f settingsFile) read() (settings, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return {}, nil
	}
	if err != nil {
		return {}, err
	}
	var found settings
	err = json.Unmarshal(data, &found, json.RejectUnknownMembers(true))
	if err := errors.Join(err, found.validate(), f.hide()); err != nil {
		return {}, fmt.Errorf("fix %s: %w", f.path, err)
	}
	return found, nil
}

func (f settingsFile) hide() error {
	info, err := os.Stat(f.path)
	if err != nil || info.Mode().Perm()&0o077 == 0 {
		return err
	}
	return os.Chmod(f.path, 0o600)
}

func (f settingsFile) put(account accountSettings) error {
	found, err := f.read()
	if err != nil {
		return err
	}
	found.put(account)
	return f.write(found)
}

func (f settingsFile) write(changed settings) error {
	data, err := json.Marshal(changed, jsontext.Multiline(true))
	if err != nil {
		return err
	}
	temporary := f.path + ".new"
	err = writeSynced(temporary, data)
	if err == nil {
		err = os.Rename(temporary, f.path)
	}
	if err != nil {
		os.Remove(temporary)
		return err
	}
	return syncFolder(filepath.Dir(f.path))
}

func writeSynced(path string, data []byte) error {
	os.Remove(path)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Sync(), file.Close())
}

func syncFolder(path string) error {
	folder, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(folder.Sync(), folder.Close())
}
