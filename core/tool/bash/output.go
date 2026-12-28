package bash

import (
	"bytes"
	"os"
)

const (
	maxShownBytes = 64_000
	maxSavedBytes = 16 << 20
)

type output struct {
	recent    []byte
	total     int
	file      *os.File
	saveError error
}

func (o *output) Write(data []byte) (int, error) {
	o.recent = append(o.recent, data...)
	o.total += len(data)
	o.save(data)
	if len(o.recent) > 2*maxShownBytes {
		kept := copy(o.recent, o.recent[len(o.recent)-maxShownBytes:])
		o.recent = o.recent[:kept]
	}
	return len(data), nil
}

func (o *output) save(data []byte) {
	if o.total <= maxShownBytes || o.total > maxSavedBytes || o.saveError != nil {
		return
	}
	if o.file == nil {
		o.file, o.saveError = createOutputFile()
		data = o.recent
	}
	if o.saveError == nil {
		_, o.saveError = o.file.Write(data)
	}
}

func (o *output) close() {
	o.file.Close()
}

func (o *output) text() string {
	if o.total == 0 {
		return "(no output)"
	}
	if o.total <= maxShownBytes {
		return string(bytes.TrimRight(o.recent, "\n"))
	}
	end := o.recent[len(o.recent)-maxShownBytes:]
	if _, wholeLines, found := bytes.Cut(end, []byte("\n")); found && len(wholeLines) > 0 {
		end = wholeLines
	}
	return o.cutNotice() + string(bytes.TrimRight(bytes.ToValidUTF8(end, nil), "\n"))
}

func (o *output) cutNotice() string {
	if o.saveError != nil {
		return "[output cut; only the end is shown]\n"
	}
	if o.total > maxSavedBytes {
		return "[output cut; only the end is shown. The first 16MB: " + o.file.Name() + "]\n"
	}
	return "[output cut; only the end is shown. Full output: " + o.file.Name() + "]\n"
}
