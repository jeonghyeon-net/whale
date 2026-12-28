package web_fetch

import (
	"bufio"
	"unicode/utf8"
)

type decoder struct {
	source *bufio.Reader
}

func (d decoder) Read(space []byte) (int, error) {
	decoded := space[:0]
	var err error
	for err == nil && len(decoded)+utf8.UTFMax <= len(space) {
		decoded, err = d.appendLetter(decoded)
	}
	if len(decoded) > 0 {
		return len(decoded), nil
	}
	return 0, err
}

func (d decoder) appendLetter(decoded []byte) ([]byte, error) {
	letter, size, err := d.source.ReadRune()
	if err != nil {
		return decoded, err
	}
	if letter == utf8.RuneError && size == 1 {
		d.source.UnreadRune()
		letter = d.readWindows1252()
	}
	return utf8.AppendRune(decoded, letter), nil
}

var windows1252 = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8d, 'Ž', 0x8f,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9d, 'ž', 'Ÿ',
}

func (d decoder) readWindows1252() rune {
	letter, _ := d.source.ReadByte()
	if letter >= 0x80 && letter < 0xa0 {
		return windows1252[letter-0x80]
	}
	return rune(letter)
}
