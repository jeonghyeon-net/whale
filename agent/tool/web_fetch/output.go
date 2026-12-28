package web_fetch

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
)

type output struct {
	maxShownBytes int
	shown         []byte
	file          *os.File
	spaceLeft     int
	err           error
}

func (o *output) Write(data []byte) (int, error) {
	shown := min(o.maxShownBytes-len(o.shown), len(data))
	if shown < len(data) && o.file == nil && o.err == nil {
		o.file, o.spaceLeft, o.err = createOutputFile()
		o.save(o.shown)
	}
	if o.file != nil {
		o.save(data)
	}
	o.shown = append(o.shown, data[:shown]...)
	return len(data), o.err
}

func (o *output) save(data []byte) {
	if o.err != nil {
		return
	}
	if len(data) > o.spaceLeft {
		o.err = errors.New("the disk has too little free space")
		return
	}
	_, o.err = o.file.Write(data)
	o.spaceLeft -= len(data)
}

func (o *output) close() {
	o.file.Close()
}

func (o *output) text() string {
	if o.file == nil && o.err == nil {
		return string(o.shown)
	}
	shown := o.shown
	if end := bytes.LastIndexByte(shown, '\n'); end > len(shown)/2 {
		shown = shown[:end]
	}
	return strings.ToValidUTF8(string(shown), "") + o.cutNotice(bytes.Count(shown, []byte("\n"))+1)
}

func (o *output) cutNotice(lastLine int) string {
	notice := fmt.Sprintf("\n\n(Content truncated after line %d.", lastLine)
	if o.err != nil {
		notice += fmt.Sprintf(" Saving the rest failed: %s.", o.err)
	}
	if o.file != nil {
		notice += " Saved text: " + o.file.Name()
	}
	return notice + ")"
}
