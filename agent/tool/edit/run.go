package edit

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"path/filepath"
	"unicode/utf8"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	target, err := filepath.EvalSymlinks(t.resolve(arguments.FilePath))
	if err != nil {
		return "", err
	}
	file, err := openLocked(ctx, target)
	if err != nil {
		return "", err
	}
	defer file.Close()
	content, err := readContent(file)
	if err != nil {
		return "", err
	}
	if !utf8.ValidString(content) && !isASCII(*arguments.NewString) {
		return "", errNotUTF8
	}
	edited, count, err := arguments.replaceIn(content)
	if err != nil {
		return "", err
	}
	if err := replaceFile(file, edited); err != nil {
		return "", err
	}
	return fmt.Sprintf("Edited %s (%d replaced)", target, count), nil
}
