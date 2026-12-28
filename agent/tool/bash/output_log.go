package bash

import (
	"errors"
	"fmt"
	"os"
)

var errDiskShare = errors.New("the share of the free disk space for one command is used up")

type outputLog struct {
	file   *os.File
	saved  int
	budget int
	err    error
}

func (l *outputLog) isEmpty() bool {
	return l.file == nil && l.err == nil
}

func (l *outputLog) append(data []byte) {
	if l.isEmpty() {
		l.file, l.budget, l.err = createLogFile()
	}
	if l.err == nil && l.saved+len(data) > l.budget {
		l.err = errDiskShare
	}
	if l.err == nil {
		count, err := l.file.Write(data)
		l.saved, l.err = l.saved+count, err
	}
}

func (l *outputLog) close() {
	l.file.Close()
}

func (l *outputLog) finish(end []byte, total int) error {
	defer l.close()
	if l.saved == total || l.file == nil {
		return l.err
	}
	file, err := os.OpenFile(l.file.Name(), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	if missing := total - l.saved - len(end); missing > 0 {
		_, err = fmt.Fprintf(file, "\n[%d bytes are not saved: %s]\n%s", missing, l.err, end)
		return err
	}
	_, err = file.Write(end[l.saved+len(end)-total:])
	return err
}

func (l *outputLog) end(size int) ([]byte, error) {
	file, err := os.Open(l.file.Name())
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	data := make([]byte, size)
	_, err = file.ReadAt(data, info.Size()-int64(size))
	return data, err
}

func (l *outputLog) describe(total int) string {
	if l.file == nil {
		return fmt.Sprintf("The rest is not saved: %s", l.err)
	}
	if l.saved == total {
		return "Full output: " + l.file.Name()
	}
	return fmt.Sprintf("The first %d bytes: %s", l.saved, l.file.Name())
}
