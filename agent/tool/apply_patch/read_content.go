package apply_patch

import (
	"errors"
	"io"
	"strings"
)

const maxFileBytes = 32 << 20

var errTooLarge = errors.New("the file is or would become larger than 32MB; use bash instead")

func readContent(file *lockedFile) (string, error) {
	if file.info.Size() > maxFileBytes {
		return "", errTooLarge
	}
	var content strings.Builder
	content.Grow(int(file.info.Size()))
	if _, err := io.Copy(&content, io.LimitReader(file, maxFileBytes)); err != nil {
		return "", err
	}
	if strings.IndexByte(content.String(), 0) >= 0 {
		return "", errors.New("this is a binary file")
	}
	return content.String(), nil
}
