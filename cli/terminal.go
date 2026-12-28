package main

import (
	"os"
	"syscall"
	"unsafe"
)

type windowSize struct{ _, columns, _, _ uint16 }

func terminalWidth() int {
	var size windowSize
	syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size)))
	return int(size.columns)
}
