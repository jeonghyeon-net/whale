package main

import "syscall"

const (
	readModeRequest  = syscall.TIOCGETA
	writeModeRequest = syscall.TIOCSETA
)
