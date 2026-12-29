package web_fetch

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"unicode/utf8"
)

var (
	charsetName     = regexp.MustCompile(`^[a-z0-9][a-z0-9_:.-]*$`)
	browserCharsets = map[string]string{
		"euc-kr": "cp949", "ks_c_5601-1987": "cp949", "ksc5601": "cp949", "x-windows-949": "cp949", "windows-949": "cp949",
		"shift_jis": "cp932", "shift-jis": "cp932", "x-sjis": "cp932", "windows-31j": "cp932",
		"gb2312": "gb18030", "gbk": "gb18030", "x-gbk": "gb18030",
	}
)

func (p *page) convert() (problem string) {
	charset := p.charset()
	if isDecodable(charset) || isUTF8(p.beginning) && !p.mayStillNeedConversion() {
		return ""
	}
	p.beginning = bytes.Clone(p.beginning)
	if charsetName.MatchString(charset) && p.convertFrom(cmp.Or(browserCharsets[charset], charset)) {
		return ""
	}
	return fmt.Sprintf("[The text is encoded as %.40q, which web_fetch cannot decode. Download it with curl and convert it with iconv.]", charset)
}

func (p *page) mayStillNeedConversion() bool {
	isPlain := !bytes.ContainsFunc(p.beginning, func(letter rune) bool { return letter >= utf8.RuneSelf })
	return isPlain && (len(p.beginning) == bufferBytes || bytes.IndexByte(p.beginning, '\x1b') >= 0)
}

func (p *page) convertFrom(charset string) (hasText bool) {
	reader, writer := io.Pipe()
	command := exec.Command("iconv", "-c", "-f", charset, "-t", "utf-8")
	command.Stdin, command.Stdout = p.content, writer
	go func() {
		command.Run()
		writer.Close()
	}()
	p.converted, p.content = reader, bufio.NewReaderSize(reader, bufferBytes)
	_, err := p.content.Peek(1)
	return err == nil
}
