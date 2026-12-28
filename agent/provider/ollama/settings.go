package ollama

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type settings struct {
	Accounts []account `json:"accounts"`
}

func readSettings(path string) ([]account, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return []account{{Name: "local", URL: localURL}}, nil
	}
	if err != nil {
		return nil, err
	}
	if err := makePrivate(path); err != nil {
		return nil, err
	}
	accounts, err := decodeAccounts(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return accounts, nil
}

func makePrivate(path string) error {
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&^0o600 == 0 {
		return err
	}
	return os.Chmod(path, 0o600)
}

func decodeAccounts(content []byte) ([]account, error) {
	var decoded settings
	if err := json.Unmarshal(content, &decoded, json.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	return checkAccounts(decoded.Accounts)
}
