package read

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"syscall"
)

const readBufferBytes = 64 << 10

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	file, err := openRegularFile(t.resolve(arguments.FilePath))
	if err != nil {
		return "", err
	}
	defer file.Close()
	window := newWindow(arguments.Offset, arguments.Limit, t.MaxOutputBytes)
	lines := bufio.NewReaderSize(file, readBufferBytes)
	for err == nil && !window.isFull {
		err = cmp.Or(ctx.Err(), window.readFrom(lines))
	}
	if err != nil && err != io.EOF {
		return "", err
	}
	return window.text()
}

func openRegularFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%s is not a regular file", path)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}
