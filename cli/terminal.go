package main

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	startKeys = "\x1b[?2004h\x1b[>1u"
	stopKeys  = "\x1b[<u\x1b[?2004l"
)

func isTerminal(file *os.File) bool {
	_, err := readMode(file)
	return err == nil
}

func windowSize() (columns, rows int) {
	var size struct{ rows, columns, _, _ uint16 }
	control(os.Stdout, syscall.TIOCGWINSZ, unsafe.Pointer(&size))
	if size.columns == 0 || size.rows == 0 {
		return 80, 24
	}
	return int(size.columns), int(size.rows)
}

type windowSizes struct{ columns, rows int }

func currentSize() windowSizes {
	columns, rows := windowSize()
	return {columns: columns, rows: rows}
}

func startKeyboard() (stop func(), err error) {
	saved, err := readMode(os.Stdin)
	if err != nil {
		return nil, err
	}
	raw := saved
	raw.Iflag &^= syscall.BRKINT | syscall.ICRNL | syscall.INLCR | syscall.IGNCR | syscall.ISTRIP | syscall.IXON
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.IEXTEN | syscall.ISIG
	raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME] = 1, 0
	if err := control(os.Stdin, writeModeRequest, unsafe.Pointer(&raw)); err != nil {
		return nil, err
	}
	os.Stdout.WriteString(startKeys)
	return func() {
		os.Stdout.WriteString(stopKeys)
		control(os.Stdin, writeModeRequest, unsafe.Pointer(&saved))
	}, nil
}

func readMode(file *os.File) (mode syscall.Termios, err error) {
	err = control(file, readModeRequest, unsafe.Pointer(&mode))
	return mode, err
}

func control(file *os.File, request uintptr, value unsafe.Pointer) error {
	_, _, failure := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), request, uintptr(value))
	if failure != 0 {
		return failure
	}
	return nil
}
