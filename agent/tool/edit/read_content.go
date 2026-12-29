package edit

import (
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const maxFileBytes = 32 << 20

var errTooLarge = errors.New("the file is or would become larger than 32MB; use bash instead")

var errNotUTF8 = errors.New("the file is not UTF-8, so only ASCII can be written into it; convert it with iconv in bash first")

func isASCII(text string) bool {
	return strings.IndexFunc(text, func(letter rune) bool { return letter >= utf8.RuneSelf }) < 0
}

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
